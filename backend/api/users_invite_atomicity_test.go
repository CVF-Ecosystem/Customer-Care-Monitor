package api_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/pkg"
	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/callbacks"
	"gorm.io/gorm/logger"
)

const (
	f07SecretPrefix = "F07Fixture9"
	f07FaultMarker  = "F07FaultMarker"
	f07OldPassword  = f07SecretPrefix + "Original"
	f07NewPassword  = f07SecretPrefix + "Invited"
	f07ReadChannels = `{"channels":"r"}`
)

type f07InvitePayload struct {
	Name        string `json:"name"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	Role        string `json:"role"`
	Permissions string `json:"permissions"`
}

type f07Case struct {
	t         *testing.T
	name      string
	rig       *r090Rig
	email     string
	tenantID  string
	userID    string
	requests  atomic.Int32
	targetIDs sync.Map
}

type f07ScopeKey struct{}

// Each mounted invitation carries a distinct scope. Middleware and control
// requests do not use it. Within an invitation only its caller goroutine
// accesses createdUserID, including its synchronous GORM callbacks.
type f07RequestScope struct {
	email         string
	createdUserID string
}

func f07QuietDB() *gorm.DB { return db.DB.Session(&gorm.Session{Logger: logger.Discard}) }

func f07Check(t *testing.T, name, code string, ok bool) {
	t.Helper()
	if !ok {
		fmt.Printf("F07-DIAG %s %s\n", name, code)
		t.Fatal("F07 assertion failed")
	}
}

func (f *f07Case) check(code string, ok bool) {
	f.t.Helper()
	f07Check(f.t, f.name, code, ok)
}

func f07Rig(t *testing.T, firstCase string) *r090Rig {
	t.Helper()
	cfg, err := mysql.ParseDSN(os.Getenv("TEST_DB_DSN"))
	f07Check(t, firstCase, "SETUP", err == nil && cfg.Net == "tcp" && cfg.Addr == "127.0.0.1:3306" &&
		cfg.User == "r170worker" && cfg.DBName == "r170f07")
	rig := newR090Rig(t)
	var schema, version string
	err = f07QuietDB().Raw("SELECT DATABASE(), VERSION()").Row().Scan(&schema, &version)
	f07Check(t, firstCase, "NATIVE_SCHEMA", err == nil && schema == "r170f07" && version == "8.0.46")
	return rig
}

func f07NewCase(t *testing.T, name string, rig *r090Rig) *f07Case {
	t.Helper()
	f := &f07Case{t: t, name: name, rig: rig, email: pkg.NewUUID() + "@example.invalid", tenantID: rig.tenantID}
	t.Cleanup(func() {
		q := f07QuietDB()
		var user models.User
		err := q.Where("email = ?", f.email).Take(&user).Error
		if err == nil {
			f.check("SETUP", q.Where("user_id = ? AND tenant_id = ?", user.ID, f.tenantID).Delete(&models.UserTenant{}).Error == nil)
			f.check("SETUP", q.Where("user_id = ?", user.ID).Delete(&models.ActivityLog{}).Error == nil)
			f.check("SETUP", q.Where("id = ? AND email = ?", user.ID, f.email).Delete(&models.User{}).Error == nil)
		} else {
			f.check("SETUP", errors.Is(err, gorm.ErrRecordNotFound))
		}
		f.targetIDs.Range(func(key, _ any) bool {
			f.check("SETUP", q.Where("user_id = ? AND tenant_id = ?", key.(string), f.tenantID).Delete(&models.UserTenant{}).Error == nil)
			return true
		})
	})
	return f
}

func (f *f07Case) seedUser() models.User {
	f.t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(f07OldPassword), bcrypt.MinCost)
	f.check("SETUP", err == nil)
	user := models.User{ID: pkg.NewUUID(), Email: f.email, Name: "Existing synthetic account",
		PasswordHash: string(hash), TokenVersion: 7, Language: "en", IsAdmin: true}
	f.check("SETUP", f07QuietDB().Create(&user).Error == nil)
	f.userID = user.ID
	saved, _ := f.read()
	return saved
}

func (f *f07Case) seedMembership(tenantID string) models.UserTenant {
	f.t.Helper()
	row := models.UserTenant{UserID: f.userID, TenantID: tenantID, Role: "member", Permissions: `{"messages":"r"}`}
	f.check("SETUP", f07QuietDB().Create(&row).Error == nil)
	return row
}

func (f *f07Case) donorTenant() string {
	f.t.Helper()
	id := pkg.NewUUID()
	tenant := models.Tenant{ID: id, Name: "Owned unrelated synthetic tenant", Slug: "f07-" + id, Settings: "{}"}
	f.check("SETUP", f07QuietDB().Create(&tenant).Error == nil)
	f.t.Cleanup(func() {
		q := f07QuietDB()
		f.check("SETUP", q.Where("tenant_id = ?", id).Delete(&models.UserTenant{}).Error == nil)
		f.check("SETUP", q.Delete(&tenant).Error == nil)
	})
	return id
}

func (f *f07Case) payload(pw string) f07InvitePayload {
	return f07InvitePayload{Name: "Invited synthetic account", Email: f.email, Password: pw, Role: "member", Permissions: f07ReadChannels}
}

func f07Request(ctx context.Context, router http.Handler, method, path, token string, payload any) *httptest.ResponseRecorder {
	var body bytes.Buffer
	if payload != nil {
		// Callers supply only the fixture's typed structs or string maps.
		_ = json.NewEncoder(&body).Encode(payload)
	}
	req := httptest.NewRequestWithContext(ctx, method, path, &body)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)
	return response
}

func (f *f07Case) invite(ctx context.Context, tenantID, token string, payload f07InvitePayload) *httptest.ResponseRecorder {
	f.requests.Add(1)
	ctx = context.WithValue(ctx, f07ScopeKey{}, &f07RequestScope{email: f.email})
	return f07Request(ctx, f.rig.router, http.MethodPost, "/api/v1/tenants/"+tenantID+"/users/invite", token, payload)
}

func (f *f07Case) ownerInvite(payload f07InvitePayload) *httptest.ResponseRecorder {
	f.t.Helper()
	return f.invite(context.Background(), f.rig.tenantID, f.rig.accessToken(f.t, f.rig.ownerID), payload)
}

func (f *f07Case) safeResponse(response *httptest.ResponseRecorder) {
	f.t.Helper()
	body := response.Body.String()
	for _, forbidden := range []string{f07SecretPrefix, f07FaultMarker, "$2a$", "$2b$", "$2y$",
		"access_token", "refresh_token", "password_hash", "SELECT ", "INSERT ", "SQLSTATE", "Field validation"} {
		f.check("OUTPUT_SAFETY", !strings.Contains(body, forbidden))
	}
	f.check("OUTPUT_SAFETY", response.Header().Get("Set-Cookie") == "")
}

func (f *f07Case) failure(response *httptest.ResponseRecorder, status int, code string) {
	f.t.Helper()
	f.safeResponse(response)
	f.check("HTTP_STATUS", response.Code == status)
	var fields map[string]string
	f.check("HTTP_STATUS", json.Unmarshal(response.Body.Bytes(), &fields) == nil && fields["error"] == code)
	if code == "weak_password" {
		f.check("PASSWORD_BOUNDARY", len(fields) == 2 && fields["message"] == "Mật khẩu không được vượt quá 72 byte")
	} else {
		f.check("OUTPUT_SAFETY", len(fields) == 1)
	}
}

func (f *f07Case) read() (models.User, models.UserTenant) {
	f.t.Helper()
	q := f07QuietDB()
	var user models.User
	var membership models.UserTenant
	err := q.Where("email = ?", f.email).Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return user, membership
	}
	f.check("PERSISTENCE", err == nil && user.ID != "")
	err = q.Where("user_id = ? AND tenant_id = ?", user.ID, f.tenantID).Take(&membership).Error
	f.check("PERSISTENCE", err == nil || errors.Is(err, gorm.ErrRecordNotFound))
	return user, membership
}

func (f *f07Case) success(response *httptest.ResponseRecorder, user models.User, membership models.UserTenant, winner f07InvitePayload) {
	f.t.Helper()
	f.safeResponse(response)
	f.check("HTTP_STATUS", response.Code == http.StatusOK)
	var fields map[string]string
	f.check("PERSISTENCE", user.ID != "" && membership.UserID == user.ID && membership.TenantID == f.tenantID &&
		membership.Role == winner.Role && membership.Permissions == winner.Permissions)
	f.check("PERSISTENCE", json.Unmarshal(response.Body.Bytes(), &fields) == nil && len(fields) == 5 &&
		fields["user_id"] == user.ID && fields["email"] == user.Email && fields["name"] == user.Name &&
		fields["role"] == membership.Role && fields["permissions"] == membership.Permissions)
}

func (f *f07Case) login(pw string, status int) string {
	f.t.Helper()
	response := f07Request(context.Background(), f.rig.router, http.MethodPost, "/api/v1/auth/login", "",
		map[string]string{"email": f.email, "password": pw})
	f.check("ACCESS", response.Code == status)
	if status != http.StatusOK {
		var failure map[string]string
		f.check("ACCESS", json.Unmarshal(response.Body.Bytes(), &failure) == nil && failure["error"] == "invalid_credentials")
		return ""
	}
	var tokens struct {
		Access string `json:"access_token"`
	}
	f.check("ACCESS", json.Unmarshal(response.Body.Bytes(), &tokens) == nil && tokens.Access != "")
	return tokens.Access
}

func f07SameUser(current, previous models.User) bool {
	return current.ID == previous.ID && current.Email == previous.Email && current.Name == previous.Name &&
		current.PasswordHash == previous.PasswordHash && current.IsAdmin == previous.IsAdmin &&
		current.TokenVersion == previous.TokenVersion && current.Language == previous.Language &&
		current.CreatedAt.Equal(previous.CreatedAt) && current.UpdatedAt.Equal(previous.UpdatedAt)
}

func (f *f07Case) sameMembership(expected models.UserTenant) {
	f.t.Helper()
	var stored models.UserTenant
	err := f07QuietDB().Where("user_id = ? AND tenant_id = ?", expected.UserID, expected.TenantID).Take(&stored).Error
	f.check("TARGET_CHANGED", err == nil && stored == expected)
}

func (f *f07Case) report(status int, beforeUsers, beforeMemberships, wantUsers, wantMemberships, duplicates, faults int) {
	f.t.Helper()
	var users, memberships int64
	q := f07QuietDB()
	f.check("PERSISTENCE", q.Model(&models.User{}).Where("email = ?", f.email).Count(&users).Error == nil)
	f.check("PERSISTENCE", q.Table("user_tenants AS memberships").Joins("JOIN users AS target ON target.id = memberships.user_id").
		Where("target.email = ? AND memberships.tenant_id = ?", f.email, f.tenantID).Count(&memberships).Error == nil)
	f.targetIDs.Range(func(key, _ any) bool {
		var orphans int64
		err := q.Table("user_tenants AS memberships").Joins("LEFT JOIN users AS target ON target.id = memberships.user_id").
			Where("memberships.user_id = ? AND memberships.tenant_id = ? AND target.id IS NULL", key.(string), f.tenantID).
			Count(&orphans).Error
		f.check("PERSISTENCE", err == nil && orphans == 0)
		return true
	})
	newUsers, newMemberships := int(users)-beforeUsers, int(memberships)-beforeMemberships
	f.check("PERSISTENCE", newUsers == wantUsers && newMemberships == wantMemberships)
	fmt.Printf("F07-CASE %s %d %d %d %d %d %d\n", f.name, f.requests.Load(), status, newUsers, newMemberships, duplicates, faults)
}

type f07CreateHooks struct {
	before func(*gorm.DB, string)
	after  func(*gorm.DB, string)
}

func (f *f07Case) scope(tx *gorm.DB) *f07RequestScope {
	if scope, ok := tx.Statement.Context.Value(f07ScopeKey{}).(*f07RequestScope); ok && scope.email == f.email {
		return scope
	}
	return nil
}

func (f *f07Case) createScope(tx *gorm.DB, scope *f07RequestScope) string {
	if scope == nil {
		return ""
	}
	switch dst := tx.Statement.Dest.(type) {
	case *models.User:
		if tx.Statement.Table == "users" && dst.Email == f.email {
			return "users"
		}
	case *models.UserTenant:
		target := f.userID
		if target == "" {
			target = scope.createdUserID
		}
		if tx.Statement.Table == "user_tenants" && target != "" && dst.UserID == target && dst.TenantID == f.tenantID {
			return "user_tenants"
		}
	}
	return ""
}

func (f *f07Case) watchCreates(hooks f07CreateHooks) {
	f.t.Helper()
	callback := db.DB.Callback().Create()
	name := "f07-" + f.name
	before, after := name+"-before", name+"-after"
	if hooks.before != nil {
		f.check("SETUP", callback.Before("gorm:create").Register(before, func(tx *gorm.DB) {
			if table := f.createScope(tx, f.scope(tx)); table != "" {
				hooks.before(tx, table)
			}
		}) == nil)
		f.t.Cleanup(func() { f.check("SETUP", callback.Remove(before) == nil) })
	}
	f.check("SETUP", callback.After("gorm:create").Before("gorm:save_after_associations").Register(after, func(tx *gorm.DB) {
		scope := f.scope(tx)
		table := f.createScope(tx, scope)
		if table == "users" {
			userID := tx.Statement.Dest.(*models.User).ID
			f.targetIDs.Store(userID, struct{}{})
			if tx.Error == nil && tx.RowsAffected == 1 {
				scope.createdUserID = userID
			}
		}
		if table != "" && hooks.after != nil {
			hooks.after(tx, table)
		}
	}) == nil)
	f.t.Cleanup(func() { f.check("SETUP", callback.Remove(after) == nil) })
}

func f07HasBoundValue(tx *gorm.DB, value string) bool {
	return slices.ContainsFunc(tx.Statement.Vars, func(arg any) bool {
		got, ok := arg.(string)
		return ok && got == value
	})
}

func (f *f07Case) watchReadFault(stage string, faults *atomic.Int32) {
	f.t.Helper()
	callback := db.DB.Callback().Query()
	name := "f07-" + f.name + "-read"
	f.check("SETUP", callback.Before("gorm:query").Register(name, func(tx *gorm.DB) {
		if tx.Error != nil || f.scope(tx) == nil {
			return
		}
		callbacks.BuildQuerySQL(tx)
		if (stage == "user_read" && tx.Statement.Table == "users" && f07HasBoundValue(tx, f.email)) ||
			(stage == "membership_read" && tx.Statement.Table == "user_tenants" && f07HasBoundValue(tx, f.userID) && f07HasBoundValue(tx, f.tenantID)) {
			faults.Add(1)
			tx.AddError(errors.New(f07FaultMarker))
		}
	}) == nil)
	f.t.Cleanup(func() { f.check("SETUP", callback.Remove(name) == nil) })
}

func TestF07InvitePasswordByteBoundary(t *testing.T) {
	rig := f07Rig(t, "ascii_72")
	for _, tc := range []struct {
		name  string
		value string
		bytes int
	}{
		{"ascii_72", f07SecretPrefix + strings.Repeat("a", 72-len(f07SecretPrefix)), 72},
		{"ascii_73", f07SecretPrefix + strings.Repeat("a", 73-len(f07SecretPrefix)), 73},
		{"utf8_72", f07SecretPrefix + strings.Repeat("é", 30) + "x", 72},
		{"utf8_73", f07SecretPrefix + strings.Repeat("é", 30) + "xy", 73},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := f07NewCase(t, tc.name, rig)
			f.check("PASSWORD_BOUNDARY", len(tc.value) == tc.bytes)
			var userAttempts, membershipAttempts atomic.Int32
			f.watchCreates(f07CreateHooks{before: func(_ *gorm.DB, table string) {
				if table == "users" {
					userAttempts.Add(1)
				} else {
					membershipAttempts.Add(1)
				}
			}})
			payload := f.payload(tc.value)
			response := f.ownerInvite(payload)
			if tc.bytes == 73 {
				f.failure(response, http.StatusBadRequest, "weak_password")
				f.check("PASSWORD_BOUNDARY", userAttempts.Load() == 0 && membershipAttempts.Load() == 0)
				f.report(response.Code, 0, 0, 0, 0, 0, 0)
				return
			}
			user, membership := f.read()
			f.success(response, user, membership, payload)
			f.check("PASSWORD_BOUNDARY", userAttempts.Load() == 1 && membershipAttempts.Load() == 1)
			f.check("PASSWORD_BOUNDARY", user.Name == payload.Name && user.Email == f.email &&
				user.Language == "vi" && user.TokenVersion == 0 && !user.IsAdmin &&
				bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(tc.value)) == nil)
			f.login(tc.value, http.StatusOK)
			f.login(tc.value[:len(tc.value)-1]+"z", http.StatusUnauthorized)
			f.report(response.Code, 0, 0, 1, 1, 0, 0)
		})
	}
	if !t.Failed() {
		fmt.Println("F07-WITNESS full_password_login_and_bounded_rejection")
	}
}

func TestF07InviteExistingAccount(t *testing.T) {
	rig := f07Rig(t, "attach_existing")
	t.Run("attach_existing", func(t *testing.T) {
		f := f07NewCase(t, "attach_existing", rig)
		before := f.seedUser()
		unrelated := f.seedMembership(f.donorTenant())
		payload := f.payload(f07NewPassword)
		response := f.ownerInvite(payload)
		user, membership := f.read()
		f.success(response, user, membership, payload)
		f.check("TARGET_CHANGED", f07SameUser(user, before))
		f.sameMembership(unrelated)
		f.login(f07OldPassword, http.StatusOK)
		f.login(f07NewPassword, http.StatusUnauthorized)
		f.report(response.Code, 1, 0, 0, 1, 0, 0)
	})
	t.Run("duplicate_membership", func(t *testing.T) {
		f := f07NewCase(t, "duplicate_membership", rig)
		before := f.seedUser()
		existing := f.seedMembership(rig.tenantID)
		payload := f.payload(f07NewPassword)
		payload.Role = "admin"
		response := f.ownerInvite(payload)
		f.failure(response, http.StatusConflict, "user_already_in_tenant")
		after, _ := f.read()
		f.check("TARGET_CHANGED", f07SameUser(after, before))
		f.sameMembership(existing)
		f.report(response.Code, 1, 1, 0, 0, 0, 0)
	})
	t.Run("invalid_password_existing", func(t *testing.T) {
		f := f07NewCase(t, "invalid_password_existing", rig)
		before := f.seedUser()
		var attempts atomic.Int32
		f.watchCreates(f07CreateHooks{before: func(*gorm.DB, string) { attempts.Add(1) }})
		response := f.ownerInvite(f.payload(f07SecretPrefix + strings.Repeat("a", 73-len(f07SecretPrefix))))
		f.failure(response, http.StatusBadRequest, "weak_password")
		after, _ := f.read()
		f.check("PASSWORD_BOUNDARY", attempts.Load() == 0)
		f.check("TARGET_CHANGED", f07SameUser(after, before))
		f.report(response.Code, 1, 0, 0, 0, 0, 0)
	})
	if !t.Failed() {
		fmt.Println("F07-WITNESS existing_account_preserved")
	}
}

func f07NativeSchema(t *testing.T) {
	t.Helper()
	const name = "new_account_race"
	q := f07QuietDB()
	var engines []string
	err := q.Raw(`SELECT ENGINE FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME IN ('users', 'user_tenants')`).Scan(&engines).Error
	f07Check(t, name, "NATIVE_SCHEMA", err == nil && slices.Equal(engines, []string{"InnoDB", "InnoDB"}))
	var uniqueEmails []string
	err = q.Raw(`SELECT INDEX_NAME FROM information_schema.STATISTICS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'users' AND NON_UNIQUE = 0
		GROUP BY INDEX_NAME HAVING COUNT(*) = 1 AND MAX(COLUMN_NAME) = 'email'`).Scan(&uniqueEmails).Error
	f07Check(t, name, "NATIVE_SCHEMA", err == nil && len(uniqueEmails) > 0)
	var membershipKey []string
	err = q.Raw(`SELECT COLUMN_NAME FROM information_schema.STATISTICS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'user_tenants' AND INDEX_NAME = 'PRIMARY' AND NON_UNIQUE = 0
		ORDER BY SEQ_IN_INDEX`).Scan(&membershipKey).Error
	f07Check(t, name, "NATIVE_SCHEMA", err == nil && slices.Equal(membershipKey, []string{"user_id", "tenant_id"}))
	var collation string
	err = q.Raw(`SELECT COLLATION_NAME FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'users' AND COLUMN_NAME = 'email'`).Row().Scan(&collation)
	f07Check(t, name, "NATIVE_SCHEMA", err == nil && strings.HasPrefix(collation, "utf8mb4_") && len(collation) <= 64)
	fmt.Println("F07-WITNESS native_constraints_and_collation")
}

func (f *f07Case) race(table string, payloads [2]f07InvitePayload) ([2]*httptest.ResponseRecorder, int) {
	f.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	arrived := make(chan struct{}, 2)
	unblock := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(unblock) }) }
	var duplicates atomic.Int32
	f.watchCreates(f07CreateHooks{
		before: func(tx *gorm.DB, actual string) {
			if actual != table {
				return
			}
			select {
			case arrived <- struct{}{}:
			case <-ctx.Done():
				tx.AddError(ctx.Err())
				return
			}
			select {
			case <-unblock:
			case <-ctx.Done():
				tx.AddError(ctx.Err())
			}
		},
		after: func(tx *gorm.DB, actual string) {
			var driverErr *mysql.MySQLError
			if actual == table && errors.As(tx.Error, &driverErr) && driverErr.Number == 1062 {
				duplicates.Add(1)
			}
		},
	})
	tokens := [2]string{f.rig.accessToken(f.t, f.rig.ownerID), f.rig.accessToken(f.t, f.rig.adminID)}
	var responses [2]*httptest.ResponseRecorder
	var workers sync.WaitGroup
	for i := range payloads {
		workers.Go(func() {
			responses[i] = f.invite(ctx, f.rig.tenantID, tokens[i], payloads[i])
		})
	}
	joined := make(chan struct{})
	go func() {
		workers.Wait()
		close(joined)
	}()
	defer func() {
		release()
		cancel()
		<-joined
	}()
	for range payloads {
		select {
		case <-arrived:
		case <-ctx.Done():
			f.check("UNIQUE_COLLISION", false)
		}
	}
	release()
	select {
	case <-joined:
	case <-ctx.Done():
		f.check("UNIQUE_COLLISION", false)
	}
	return responses, int(duplicates.Load())
}

func TestF07InviteConcurrentSameTenant(t *testing.T) {
	rig := f07Rig(t, "new_account_race")
	f07NativeSchema(t)
	for _, tc := range []struct {
		name, table, conflict string
		existing              bool
	}{
		{"new_account_race", "users", "invite_conflict", false},
		{"existing_membership_race", "user_tenants", "user_already_in_tenant", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := f07NewCase(t, tc.name, rig)
			var original models.User
			beforeUsers, newUsers := 0, 1
			if tc.existing {
				original = f.seedUser()
				beforeUsers, newUsers = 1, 0
			}
			payloads := [2]f07InvitePayload{f.payload(f07SecretPrefix + "ContenderA"), f.payload(f07SecretPrefix + "ContenderB")}
			payloads[0].Name = "Synthetic contender A"
			payloads[1].Name, payloads[1].Role, payloads[1].Permissions = "Synthetic contender B", "admin", `{"jobs":"rw"}`
			responses, duplicates := f.race(tc.table, payloads)
			f.check("UNIQUE_COLLISION", duplicates == 1)
			winner := 0
			if responses[1].Code == http.StatusOK {
				winner = 1
			}
			f.failure(responses[1-winner], http.StatusConflict, tc.conflict)
			user, membership := f.read()
			f.success(responses[winner], user, membership, payloads[winner])
			if tc.existing {
				f.check("TARGET_CHANGED", f07SameUser(user, original))
			} else {
				f.check("TARGET_CHANGED", user.Name == payloads[winner].Name &&
					bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(payloads[winner].Password)) == nil &&
					bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(payloads[1-winner].Password)) != nil)
			}
			retry := f.ownerInvite(payloads[1-winner])
			f.failure(retry, http.StatusConflict, "user_already_in_tenant")
			finalUser, finalMembership := f.read()
			f.check("TARGET_CHANGED", f07SameUser(finalUser, user) && finalMembership == membership)
			f.report(responses[winner].Code, beforeUsers, 0, newUsers, 1, duplicates, 0)
		})
	}
	if !t.Failed() {
		fmt.Println("F07-WITNESS native_user_and_membership_collision")
	}
}

func TestF07InviteWriteFailuresRollback(t *testing.T) {
	rig := f07Rig(t, "user_read")
	for _, tc := range []struct {
		name, table string
		existing    bool
	}{
		{"user_read", "", false},
		{"membership_read", "", true},
		{"user_insert", "users", false},
		{"membership_insert_new_user", "user_tenants", false},
		{"membership_insert_existing_user", "user_tenants", true},
		{"known_aborted_commit", "user_tenants", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := f07NewCase(t, tc.name, rig)
			var original models.User
			baselineUsers := 0
			if tc.existing {
				original = f.seedUser()
				baselineUsers = 1
			}
			var faults, nativeUserInserts, nativeMemberInserts atomic.Int32
			var rolledBack atomic.Bool
			if tc.table == "" {
				f.watchReadFault(tc.name, &faults)
			}
			f.watchCreates(f07CreateHooks{
				before: func(tx *gorm.DB, table string) {
					if tc.name != "known_aborted_commit" && tc.table == table {
						faults.Add(1)
						tx.AddError(errors.New(f07FaultMarker))
					}
				},
				after: func(tx *gorm.DB, table string) {
					if tx.Error != nil || tx.RowsAffected != 1 {
						return
					}
					if table == "users" {
						nativeUserInserts.Add(1)
						return
					}
					nativeMemberInserts.Add(1)
					if tc.name == "known_aborted_commit" {
						if native, ok := tx.Statement.ConnPool.(*sql.Tx); ok && native.Rollback() == nil {
							rolledBack.Store(true)
							faults.Add(1)
						}
					}
				},
			})
			response := f.ownerInvite(f.payload(f07NewPassword))
			f.failure(response, http.StatusInternalServerError, "invite_unavailable")
			f.check("FAULT_NOT_EXERCISED", faults.Load() == 1)
			if tc.name == "known_aborted_commit" {
				f.check("COMMIT_OUTCOME", rolledBack.Load() && nativeUserInserts.Load() == 1 && nativeMemberInserts.Load() == 1)
			} else if tc.name == "membership_insert_new_user" {
				f.check("PERSISTENCE", nativeUserInserts.Load() == 1 && nativeMemberInserts.Load() == 0)
			} else {
				f.check("PERSISTENCE", nativeUserInserts.Load() == 0 && nativeMemberInserts.Load() == 0)
			}
			user, membership := f.read()
			f.check("PERSISTENCE", membership.UserID == "")
			if tc.existing {
				f.check("TARGET_CHANGED", f07SameUser(user, original))
			} else {
				f.check("PERSISTENCE", user.ID == "")
			}
			f.report(response.Code, baselineUsers, 0, 0, 0, 0, int(faults.Load()))
		})
	}
	if !t.Failed() {
		fmt.Println("F07-WITNESS known_abort_and_read_write_rollback")
	}
}

func TestF07InviteMountedAccess(t *testing.T) {
	rig := f07Rig(t, "anonymous_denied")
	for _, tc := range []struct {
		name, actor, reason string
		status              int
	}{
		{"anonymous_denied", "", "authorization_required", http.StatusUnauthorized},
		{"member_denied", rig.memberID, "insufficient_role", http.StatusForbidden},
		{"foreign_tenant_denied", rig.ownerID, "tenant_access_denied", http.StatusForbidden},
		{"invalid_role_denied", rig.ownerID, "invalid_request", http.StatusBadRequest},
		{"admin_invites_member", rig.adminID, "", http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := f07NewCase(t, tc.name, rig)
			tenant := rig.tenantID
			if tc.name == "foreign_tenant_denied" {
				tenant = f.donorTenant()
				f.tenantID = tenant
			}
			payload := f.payload(f07NewPassword)
			if tc.name == "invalid_role_denied" {
				payload.Role = "owner"
			}
			token := ""
			if tc.actor != "" {
				token = rig.accessToken(t, tc.actor)
			}
			var attempts atomic.Int32
			f.watchCreates(f07CreateHooks{before: func(*gorm.DB, string) { attempts.Add(1) }})
			response := f.invite(context.Background(), tenant, token, payload)
			if tc.reason != "" {
				f.failure(response, tc.status, tc.reason)
				f.check("ACCESS", attempts.Load() == 0)
				f.report(response.Code, 0, 0, 0, 0, 0, 0)
				return
			}
			user, membership := f.read()
			f.success(response, user, membership, payload)
			f.check("ACCESS", attempts.Load() == 2)
			loggedIn := f.login(payload.Password, http.StatusOK)
			base := "/api/v1/tenants/" + rig.tenantID
			me := f07Request(context.Background(), rig.router, http.MethodGet, base+"/me", loggedIn, nil)
			var profile struct {
				Role        string `json:"role"`
				Permissions string `json:"permissions"`
			}
			var permissions map[string]string
			f.check("ACCESS", me.Code == http.StatusOK && json.Unmarshal(me.Body.Bytes(), &profile) == nil &&
				profile.Role == "member" && profile.Permissions == membership.Permissions &&
				json.Unmarshal([]byte(profile.Permissions), &permissions) == nil && len(permissions) == 1 && permissions["channels"] == "r")
			channels := f07Request(context.Background(), rig.router, http.MethodGet, base+"/channels", loggedIn, nil)
			jobs := f07Request(context.Background(), rig.router, http.MethodGet, base+"/jobs", loggedIn, nil)
			f.check("ACCESS", channels.Code == http.StatusOK)
			f.failure(jobs, http.StatusForbidden, "permission_denied")
			f.report(response.Code, 0, 0, 1, 1, 0, 0)
		})
	}
	if !t.Failed() {
		fmt.Println("F07-WITNESS committed_response_and_mounted_permission")
	}
	fmt.Println("F07-HTTP-LISTENERS 0")
}
