package handlers

import (
	"errors"
	"log"
	"net/http"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/api/middleware"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/pkg/password"
	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

type TenantUserResponse struct {
	UserID      string `json:"user_id"`
	Email       string `json:"email"`
	Name        string `json:"name"`
	Role        string `json:"role"`
	Permissions string `json:"permissions"`
}

func ListTenantUsers(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)

	var userTenants []models.UserTenant
	db.DB.Where("tenant_id = ?", tenantID).Find(&userTenants)

	var results []TenantUserResponse
	for _, ut := range userTenants {
		var user models.User
		if err := db.DB.Where("id = ?", ut.UserID).First(&user).Error; err == nil {
			results = append(results, TenantUserResponse{
				UserID:      user.ID,
				Email:       user.Email,
				Name:        user.Name,
				Role:        ut.Role,
				Permissions: ut.Permissions,
			})
		}
	}

	c.JSON(http.StatusOK, results)
}

func InviteUser(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)

	var req struct {
		Name        string `json:"name" binding:"required"`
		Email       string `json:"email" binding:"required,email"`
		Password    string `json:"password" binding:"required"`
		Role        string `json:"role" binding:"required,oneof=admin member"`
		Permissions string `json:"permissions"` // JSON permissions for member role
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request"})
		return
	}
	if err := validatePasswordComplexity(req.Password); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "weak_password", "message": err.Error()})
		return
	}

	errMembershipConflict := errors.New("user_already_in_tenant")
	errAccountConflict := errors.New("invite_conflict")
	var membership models.UserTenant
	var user models.User
	err := db.DB.WithContext(c.Request.Context()).Session(&gorm.Session{Logger: logger.Discard}).Transaction(func(tx *gorm.DB) error {
		readErr := tx.Where("email = ?", req.Email).Take(&user).Error
		switch {
		case errors.Is(readErr, gorm.ErrRecordNotFound):
			hash, err := password.Hash(req.Password)
			if err != nil {
				return err
			}
			user = models.User{
				ID:           uuid.New().String(),
				Email:        req.Email,
				Name:         req.Name,
				PasswordHash: hash,
				Language:     "vi",
			}
			if err := tx.Create(&user).Error; err != nil {
				if inviteDuplicate(err) {
					return errAccountConflict
				}
				return err
			}
		case readErr != nil:
			return readErr
		}

		var existing models.UserTenant
		readErr = tx.Where("user_id = ? AND tenant_id = ?", user.ID, tenantID).Take(&existing).Error
		switch {
		case readErr == nil:
			return errMembershipConflict
		case !errors.Is(readErr, gorm.ErrRecordNotFound):
			return readErr
		}

		membership = models.UserTenant{
			UserID: user.ID, TenantID: tenantID, Role: req.Role, Permissions: req.Permissions,
		}
		if err := tx.Create(&membership).Error; err != nil {
			if inviteDuplicate(err) {
				return errMembershipConflict
			}
			return err
		}
		return nil
	})
	switch {
	case errors.Is(err, errMembershipConflict):
		c.JSON(http.StatusConflict, gin.H{"error": "user_already_in_tenant"})
		return
	case errors.Is(err, errAccountConflict):
		c.JSON(http.StatusConflict, gin.H{"error": "invite_conflict"})
		return
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "invite_unavailable"})
		return
	}

	c.JSON(http.StatusOK, TenantUserResponse{
		UserID:      membership.UserID,
		Email:       user.Email,
		Name:        user.Name,
		Role:        membership.Role,
		Permissions: membership.Permissions,
	})
}

func inviteDuplicate(err error) bool {
	var native *mysql.MySQLError
	return errors.As(err, &native) && native.Number == 1062
}

func UpdateUserRole(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := c.Param("userId")
	currentUserID := middleware.GetUserID(c)
	currentRole := middleware.GetTenantRole(c)

	// Can't change own role
	if userID == currentUserID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot_change_own_role"})
		return
	}

	var req struct {
		Role        string `json:"role" binding:"required,oneof=owner admin member"`
		Permissions string `json:"permissions"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request"})
		return
	}

	// Role hierarchy: owner can manage all, admin can only manage members
	var targetUT models.UserTenant
	if err := db.DB.Where("user_id = ? AND tenant_id = ?", userID, tenantID).First(&targetUT).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user_not_in_tenant"})
		return
	}
	if currentRole == "admin" && (targetUT.Role == "owner" || targetUT.Role == "admin") {
		c.JSON(http.StatusForbidden, gin.H{"error": "admin_cannot_manage_owner_or_admin"})
		return
	}

	updates := map[string]interface{}{"role": req.Role}
	if req.Permissions != "" {
		updates["permissions"] = req.Permissions
	}
	db.DB.Model(&models.UserTenant{}).
		Where("user_id = ? AND tenant_id = ?", userID, tenantID).
		Updates(updates)

	c.JSON(http.StatusOK, gin.H{"message": "role_updated"})
}

func ResetUserPassword(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := c.Param("userId")
	actorRole := middleware.GetTenantRole(c)

	var req struct {
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request"})
		return
	}

	errResetForbidden := errors.New("reset_forbidden")
	errWeakPassword := errors.New("weak_password")
	errPasswordHashFailed := errors.New("password_hash_failed")
	weakPasswordMessage := ""
	err := db.DB.Transaction(func(tx *gorm.DB) error {
		// Serialize the hierarchy decision with concurrent role changes. The lock
		// remains held until the password hash and token-version increment commit.
		var ut models.UserTenant
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ? AND tenant_id = ?", userID, tenantID).First(&ut).Error; err != nil {
			return err
		}
		if actorRole != "owner" && actorRole != "admin" {
			return errResetForbidden
		}
		if actorRole == "admin" && ut.Role != "member" {
			return errResetForbidden
		}

		// Validate password complexity (same rules as registration).
		if err := validatePasswordComplexity(req.Password); err != nil {
			weakPasswordMessage = err.Error()
			return errWeakPassword
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return errPasswordHashFailed
		}

		result := tx.Model(&models.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
			"password_hash": string(hash),
			"token_version": gorm.Expr("token_version + 1"), // invalidate existing sessions atomically
		})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
	if err != nil {
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "user_not_in_tenant"})
		case errors.Is(err, errResetForbidden):
			c.JSON(http.StatusForbidden, gin.H{"error": "admin_cannot_manage_owner_or_admin"})
		case errors.Is(err, errWeakPassword):
			c.JSON(http.StatusBadRequest, gin.H{"error": "weak_password", "message": weakPasswordMessage})
		case errors.Is(err, errPasswordHashFailed):
			c.JSON(http.StatusInternalServerError, gin.H{"error": "password_hash_failed"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "password_reset_failed"})
		}
		return
	}

	log.Printf("[security] password reset: user=%s reset_by=%s tenant=%s", userID, middleware.GetUserID(c), tenantID)
	c.JSON(http.StatusOK, gin.H{"message": "password_reset"})
}

func RemoveUserFromTenant(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	userID := c.Param("userId")
	currentUserID := middleware.GetUserID(c)

	// Can't remove self
	if userID == currentUserID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot_remove_self"})
		return
	}

	result := db.DB.Where("user_id = ? AND tenant_id = ?", userID, tenantID).
		Delete(&models.UserTenant{})
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "user_not_in_tenant"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "user_removed"})
}
