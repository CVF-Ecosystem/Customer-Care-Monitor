package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/ai"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/aisettings"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/api/middleware"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/config"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/pkg"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// Tham số của riêng phép thử API key — cố ý đặt cực nhỏ để mỗi lần bấm kiểm tra
// chỉ tốn vài token, không liên quan tới cấu hình dùng khi chạy đánh giá thật.
const (
	testKeyMaxTokens    = 16
	testKeySystemPrompt = "Trả lời đúng một từ: OK"
	testKeyUserMessage  = "ping"
)

// GetSettings returns all non-secret settings for the tenant
func GetSettings(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)

	var settings []models.AppSetting
	if err := db.DB.WithContext(c.Request.Context()).Where("tenant_id = ?", tenantID).Find(&settings).Error; err != nil {
		writeAISettingsError(c, aisettings.ErrUnavailable)
		return
	}
	var encryption string
	if cfg, err := config.Load(); err == nil {
		encryption = cfg.EncryptionKey
	}
	snapshot := aisettings.FromRows(tenantID, encryption, settings)
	result := make(map[string]string)
	for _, row := range settings {
		switch {
		case aisettings.InternalSetting(row.SettingKey), row.SettingKey == "ai_api_key":
			continue
		case row.SettingKey == "ai_base_url":
			if snapshot.BaseURL != "" {
				result[row.SettingKey] = snapshot.BaseURL
			}
		case row.SettingKey == "ai_model":
			result[row.SettingKey] = snapshot.Model
		case row.ValuePlain != "":
			result[row.SettingKey] = row.ValuePlain
		case len(row.ValueEncrypted) > 0:
			result[row.SettingKey] = aisettings.Mask
		}
	}
	if snapshot.HasStoredKey {
		result["ai_api_key"] = aisettings.Mask
	}
	var tenant models.Tenant
	db.DB.First(&tenant, "id = ?", tenantID)
	response := aiSettingsProjection(snapshot)
	response["settings"] = result
	response["tenant"] = gin.H{
		"name":     tenant.Name,
		"timezone": getSettingValue(settings, "timezone", "Asia/Ho_Chi_Minh"),
		"language": getSettingValue(settings, "language", "vi"),
	}
	c.JSON(http.StatusOK, response)
}

func aiSettingsProjection(snapshot aisettings.Snapshot) gin.H {
	return gin.H{"ai_config_revision": snapshot.Revision, "ai_key_state": snapshot.KeyState,
		"ai_effective_base_url": snapshot.EffectiveBaseURL}
}

func writeAISettingsError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, aisettings.ErrConflict):
		c.JSON(http.StatusConflict, gin.H{"error": "ai_settings_conflict"})
	case errors.Is(err, aisettings.ErrKeyRequired):
		c.JSON(http.StatusConflict, gin.H{"error": "ai_destination_key_required"})
	case errors.Is(err, aisettings.ErrInvalid):
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request"})
	default:
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "ai_settings_unavailable"})
	}
}

func getSettingValue(settings []models.AppSetting, key, defaultVal string) string {
	for _, s := range settings {
		if s.SettingKey == key && s.ValuePlain != "" {
			return s.ValuePlain
		}
	}
	return defaultVal
}

// SaveAISettings saves one complete tenant provider configuration.
func SaveAISettings(c *gin.Context) {
	var req struct {
		Provider         string  `json:"provider" binding:"required,oneof=claude gemini openai xai"`
		APIKey           string  `json:"api_key"`
		Model            string  `json:"model"`
		BaseURL          *string `json:"base_url"`
		ExpectedRevision *string `json:"expected_revision"`
		BatchMode        string  `json:"batch_mode"`
		BatchSize        string  `json:"batch_size"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ExpectedRevision == nil {
		writeAISettingsError(c, aisettings.ErrInvalid)
		return
	}
	cfg, err := config.Load()
	if err != nil {
		writeAISettingsError(c, err)
		return
	}
	snapshot, err := aisettings.Save(c.Request.Context(), db.DB, middleware.GetTenantID(c), cfg.EncryptionKey,
		aisettings.Input{Provider: req.Provider, APIKey: req.APIKey, Model: req.Model, BaseURL: req.BaseURL,
			ExpectedRevision: *req.ExpectedRevision, BatchMode: req.BatchMode, BatchSize: req.BatchSize})
	if err != nil {
		writeAISettingsError(c, err)
		return
	}
	response := aiSettingsProjection(snapshot)
	response["message"] = "saved"
	c.JSON(http.StatusOK, response)
}

// SaveAnalysisSettings saves the batch preferences together.
func SaveAnalysisSettings(c *gin.Context) {
	var req struct {
		BatchMode string `json:"batch_mode" binding:"required"`
		BatchSize string `json:"batch_size"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		writeAISettingsError(c, aisettings.ErrInvalid)
		return
	}
	if err := aisettings.SaveBatch(c.Request.Context(), db.DB, middleware.GetTenantID(c), req.BatchMode, req.BatchSize); err != nil {
		writeAISettingsError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "saved"})
}

const testKeyTimeout = 30 * time.Second

// classifyProviderError quy lỗi từ nhà cung cấp về một lý do dễ hiểu cho người
// dùng. Không trả nguyên văn lỗi ra ngoài để tránh lộ chi tiết nội bộ.
func classifyProviderError(err error) (code string, message string) {
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "401") || strings.Contains(msg, "403") ||
		strings.Contains(msg, "unauthenticated") || strings.Contains(msg, "permission") ||
		strings.Contains(msg, "api key not valid") || strings.Contains(msg, "invalid_api_key") ||
		strings.Contains(msg, "incorrect api key") || strings.Contains(msg, "invalid api key") ||
		strings.Contains(msg, "api key") || strings.Contains(msg, "authentication"):
		return "invalid_api_key", "API key không hợp lệ hoặc không có quyền truy cập"
	case strings.Contains(msg, "429") || strings.Contains(msg, "quota") ||
		strings.Contains(msg, "rate") || strings.Contains(msg, "resource_exhausted"):
		return "quota_exceeded", "API key đã hết hạn mức hoặc bị giới hạn tần suất"
	case strings.Contains(msg, "404") || strings.Contains(msg, "not found") ||
		strings.Contains(msg, "model"):
		return "model_unavailable", "Model đang chọn không dùng được với API key này"
	case strings.Contains(msg, "timeout") || strings.Contains(msg, "deadline") ||
		strings.Contains(msg, "connection") || strings.Contains(msg, "no such host"):
		return "connection_failed", "Không kết nối được tới nhà cung cấp"
	default:
		return "test_failed", "Gọi thử tới nhà cung cấp không thành công"
	}
}

// TestAIKey tests only the saved configuration captured at request entry.
func TestAIKey(c *gin.Context) {
	snapshot, err := readAISettings(c)
	if err != nil {
		writeAISettingsError(c, err)
		return
	}
	reply := gin.H{"ai_config_revision": snapshot.Revision}
	key, err := snapshot.Credential()
	if err != nil {
		reply["error"] = "ai_destination_key_required"
		c.JSON(http.StatusConflict, reply)
		return
	}
	client, err := ai.NewBoundProvider(snapshot.Provider, snapshot.EffectiveBaseURL, snapshot.Model, key, testKeyMaxTokens)
	if err != nil {
		reply["error"] = "invalid_request"
		c.JSON(http.StatusBadRequest, reply)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), testKeyTimeout)
	defer cancel()
	_, err = client.AnalyzeChat(ctx, testKeySystemPrompt, testKeyUserMessage)
	if err != nil {
		reply["error"], reply["message"] = classifyProviderError(err)
		c.JSON(http.StatusBadRequest, reply)
		return
	}
	reply["status"], reply["message"] = "ok", "Kết nối thành công"
	reply["provider"], reply["model"] = snapshot.Provider, snapshot.Model
	c.JSON(http.StatusOK, reply)
}

func readAISettings(c *gin.Context) (aisettings.Snapshot, error) {
	cfg, err := config.Load()
	if err != nil {
		return aisettings.Snapshot{}, aisettings.ErrUnavailable
	}
	return aisettings.Read(c.Request.Context(), db.DB, middleware.GetTenantID(c), cfg.EncryptionKey)
}

// SaveGeneralSettings saves general tenant settings
func SaveGeneralSettings(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		CompanyName  string  `json:"company_name"`
		Timezone     string  `json:"timezone"`
		Language     string  `json:"language"`
		ExchangeRate float64 `json:"exchange_rate_vnd"`
		AppURL       string  `json:"app_url"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "details": err.Error()})
		return
	}

	// Update tenant name
	if req.CompanyName != "" {
		db.DB.Model(&models.Tenant{}).Where("id = ?", tenantID).Updates(map[string]interface{}{
			"name":       req.CompanyName,
			"updated_at": time.Now(),
		})
	}

	// Save timezone and language as settings
	if req.Timezone != "" {
		upsertSetting(tenantID, "timezone", req.Timezone, nil)
	}
	if req.Language != "" {
		upsertSetting(tenantID, "language", req.Language, nil)
	}
	if req.ExchangeRate > 0 {
		upsertSetting(tenantID, "exchange_rate_vnd", fmt.Sprintf("%.0f", req.ExchangeRate), nil)
	}

	// Strip trailing slash from app URL
	appURL := strings.TrimRight(req.AppURL, "/")
	upsertSetting(tenantID, "app_url", appURL, nil)

	c.JSON(http.StatusOK, gin.H{"message": "saved"})
}

// ChangePassword changes the user's password
func ChangePassword(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var req struct {
		CurrentPassword string `json:"current_password" binding:"required"`
		NewPassword     string `json:"new_password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "details": err.Error()})
		return
	}
	if err := validatePasswordComplexity(req.NewPassword); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "weak_password", "message": err.Error()})
		return
	}

	var user models.User
	if err := db.DB.First(&user, "id = ?", userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user_not_found"})
		return
	}

	// Verify current password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.CurrentPassword)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "wrong_current_password"})
		return
	}

	// Hash new password
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "hash_failed"})
		return
	}

	if err := db.DB.Model(&user).Updates(map[string]interface{}{
		"password_hash": string(hash),
		"updated_at":    time.Now(),
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "update_failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "password_changed"})
}

// allowedSettingKeys is a whitelist of keys that can be set via the SaveSetting API.
// Sensitive keys like ai_api_key must be set through dedicated endpoints.
var allowedSettingKeys = map[string]bool{
	"onboarding_dismissed": true,
	"language":             true,
	"timezone":             true,
	"date_format":          true,
	"notification_enabled": true,
	"sync_interval":        true,
	"default_ai_provider":  true,
	"default_ai_model":     true,
}

// SaveSetting saves a single key-value setting
func SaveSetting(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	var req struct {
		Key   string `json:"key" binding:"required"`
		Value string `json:"value" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request"})
		return
	}
	if !allowedSettingKeys[req.Key] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "setting_key_not_allowed"})
		return
	}
	upsertSetting(tenantID, req.Key, req.Value, nil)
	c.JSON(http.StatusOK, gin.H{"message": "saved"})
}

func upsertSetting(tenantID, key, plainValue string, encryptedValue []byte) {
	var existing models.AppSetting
	result := db.DB.Where("tenant_id = ? AND setting_key = ?", tenantID, key).First(&existing)

	if result.Error == nil {
		// Update
		updates := map[string]interface{}{"updated_at": time.Now()}
		if plainValue != "" {
			updates["value_plain"] = plainValue
			updates["value_encrypted"] = nil
		}
		if encryptedValue != nil {
			updates["value_encrypted"] = encryptedValue
			updates["value_plain"] = ""
		}
		db.DB.Model(&existing).Updates(updates)
	} else {
		// Create
		setting := models.AppSetting{
			ID:             pkg.NewUUID(),
			TenantID:       tenantID,
			SettingKey:     key,
			ValuePlain:     plainValue,
			ValueEncrypted: encryptedValue,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		}
		db.DB.Create(&setting)
	}
}
