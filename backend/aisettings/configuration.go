package aisettings

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"unicode"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/ai"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/pkg"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

const (
	providerKey      = "ai_provider"
	modelKey         = "ai_model"
	baseKey          = "ai_base_url"
	apiKey           = "ai_api_key"
	bindingKey       = "ai_key_binding"
	revisionKey      = "ai_config_revision"
	batchModeKey     = "ai_batch_mode"
	batchSizeKey     = "ai_batch_size"
	cacheKey         = "ai_models_cache"
	legacyFetchedKey = "ai_models_fetched_at"
	Mask             = "••••••••"
	KeyMissing       = "missing"
	KeyReady         = "ready"
	KeyRebind        = "rebind_required"
	cipherCapacity   = 2048
)

var (
	ErrInvalid     = errors.New("invalid AI settings")
	ErrConflict    = errors.New("AI settings changed")
	ErrKeyRequired = errors.New("AI destination requires a credential")
	ErrUnavailable = errors.New("AI settings unavailable")
	ErrCredential  = errors.New("AI credential unavailable")
	settingKeys    = []string{providerKey, modelKey, baseKey, apiKey, bindingKey, revisionKey, batchModeKey, batchSizeKey, cacheKey}
)

type Snapshot struct {
	Tenant, Provider, Model, BaseURL, EffectiveBaseURL, Revision, KeyState string
	HasStoredKey, BatchMode                                                bool
	BatchSize                                                              int
	credential, cache                                                      string
	keyCipher, bindingCipher                                               []byte
}

func (s Snapshot) Credential() (string, error) {
	if s.KeyState != KeyReady || s.credential == "" {
		return "", ErrCredential
	}
	return s.credential, nil
}

func (s Snapshot) Cache() string { return s.cache }

type Input struct {
	Provider, Model, APIKey, ExpectedRevision, BatchMode, BatchSize string
	BaseURL                                                         *string
}

type binding struct {
	Tenant, Provider, Endpoint, Revision string
	Digest                               [sha256.Size]byte
}

func InternalSetting(key string) bool {
	switch key {
	case bindingKey, revisionKey, cacheKey, legacyFetchedKey:
		return true
	default:
		return false
	}
}

func query(db *gorm.DB, tenant string) ([]models.AppSetting, error) {
	var rows []models.AppSetting
	err := db.Where("tenant_id = ? AND setting_key IN ?", tenant, settingKeys).Find(&rows).Error
	return rows, err
}

// ReadBatch supports explicitly injected analyzers without loading a credential.
func ReadBatch(ctx context.Context, db *gorm.DB, tenant string) (bool, int) {
	var rows []models.AppSetting
	err := db.WithContext(ctx).Where("tenant_id = ? AND setting_key IN ?", tenant,
		[]string{batchModeKey, batchSizeKey}).Find(&rows).Error
	if err != nil {
		return true, 5
	}
	snapshot := FromRows(tenant, "", rows)
	return snapshot.BatchMode, snapshot.BatchSize
}

func Read(ctx context.Context, db *gorm.DB, tenant, encryption string) (Snapshot, error) {
	rows, err := query(db.WithContext(ctx).Session(&gorm.Session{Logger: logger.Discard}), tenant)
	if err != nil {
		return Snapshot{}, ErrUnavailable
	}
	return FromRows(tenant, encryption, rows), nil
}

func FromRows(tenant, encryption string, rows []models.AppSetting) Snapshot {
	var s Snapshot
	s.Tenant, s.KeyState = tenant, KeyMissing
	s.BatchMode, s.BatchSize = true, 5
	for _, row := range rows {
		switch row.SettingKey {
		case providerKey:
			s.Provider = row.ValuePlain
		case modelKey:
			s.Model = row.ValuePlain
		case baseKey:
			s.BaseURL = row.ValuePlain
		case apiKey:
			s.HasStoredKey = row.ValuePlain != "" || len(row.ValueEncrypted) > 0
			s.keyCipher = row.ValueEncrypted
		case bindingKey:
			s.bindingCipher = row.ValueEncrypted
		case revisionKey:
			s.Revision = row.ValuePlain
		case batchModeKey:
			s.BatchMode = row.ValuePlain != "false"
		case batchSizeKey:
			if n, err := strconv.Atoi(row.ValuePlain); err == nil && n > 0 && n <= 30 {
				s.BatchSize = n
			}
		case cacheKey:
			s.cache = row.ValuePlain
		}
	}

	// Claude remains the display default for an empty settings form only.
	uiProvider := s.Provider
	if uiProvider == "" {
		uiProvider = "claude"
	}
	endpoint, err := ai.NormalizeDestination(uiProvider, s.BaseURL)
	if err != nil {
		s.BaseURL = ""
	} else {
		s.EffectiveBaseURL = endpoint
	}
	invalidModel := s.Model != "" && ai.ValidateModel(uiProvider, s.Model) != nil
	if s.Model == "" || invalidModel {
		s.Model = ai.DefaultModel(uiProvider)
	}
	if !s.HasStoredKey {
		return s
	}
	s.KeyState = KeyRebind
	if err != nil || invalidModel || s.Provider == "" || s.Revision == "" || len(s.bindingCipher) == 0 || len(s.keyCipher) == 0 {
		return s
	}
	metadata, err := pkg.Decrypt(s.bindingCipher, encryption)
	if err != nil {
		return s
	}
	var stored binding
	want := binding{tenant, s.Provider, s.EffectiveBaseURL, s.Revision, sha256.Sum256(s.keyCipher)}
	if json.Unmarshal(metadata, &stored) != nil || stored != want {
		return s
	}
	plaintext, err := pkg.Decrypt(s.keyCipher, encryption)
	if err != nil || len(plaintext) == 0 {
		return s
	}
	s.credential = string(plaintext)
	if strings.Contains(s.Model, s.credential) {
		s.Model = ai.DefaultModel(s.Provider)
		s.credential = ""
		return s
	}
	s.KeyState = KeyReady
	return s
}

func inTenantTransaction(ctx context.Context, db *gorm.DB, tenant string, work func(*gorm.DB) error) error {
	return db.WithContext(ctx).Session(&gorm.Session{Logger: logger.Discard}).Transaction(func(tx *gorm.DB) error {
		var owner models.Tenant
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").Where("id = ?", tenant).Take(&owner).Error; err != nil {
			return ErrUnavailable
		}
		return work(tx)
	})
}

func put(tx *gorm.DB, tenant, key, value string, encrypted []byte) error {
	row := models.AppSetting{ID: pkg.NewUUID(), TenantID: tenant, SettingKey: key, ValuePlain: value, ValueEncrypted: encrypted}
	err := tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "tenant_id"}, {Name: "setting_key"}},
		DoUpdates: clause.AssignmentColumns([]string{"value_plain", "value_encrypted", "updated_at"}),
	}).Create(&row).Error
	if err != nil {
		return ErrUnavailable
	}
	return nil
}

func validBatch(mode, size string) bool {
	if mode != "" && mode != "true" && mode != "false" {
		return false
	}
	if size != "" {
		n, err := strconv.Atoi(size)
		return err == nil && n >= 1 && n <= 30
	}
	return true
}

func writeBatch(tx *gorm.DB, tenant, mode, size string) error {
	if mode != "" {
		if err := put(tx, tenant, batchModeKey, mode, nil); err != nil {
			return err
		}
	}
	if size != "" {
		return put(tx, tenant, batchSizeKey, size, nil)
	}
	return nil
}

func SaveBatch(ctx context.Context, db *gorm.DB, tenant, mode, size string) error {
	if mode == "" || !validBatch(mode, size) {
		return ErrInvalid
	}
	return inTenantTransaction(ctx, db, tenant, func(tx *gorm.DB) error {
		return writeBatch(tx, tenant, mode, size)
	})
}

func Save(ctx context.Context, db *gorm.DB, tenant, encryption string, input Input) (Snapshot, error) {
	if strings.TrimSpace(input.APIKey) == Mask || strings.TrimSpace(input.APIKey) == "" {
		input.APIKey = ""
	}
	if !validBatch(input.BatchMode, input.BatchSize) || len(input.APIKey) > cipherCapacity ||
		strings.IndexFunc(input.APIKey, unicode.IsControl) >= 0 {
		return Snapshot{}, ErrInvalid
	}
	if _, err := ai.NormalizeDestination(input.Provider, ""); err != nil {
		return Snapshot{}, ErrInvalid
	}
	if input.BaseURL != nil {
		if _, err := ai.NormalizeDestination(input.Provider, *input.BaseURL); err != nil {
			return Snapshot{}, ErrInvalid
		}
	}

	var saved Snapshot
	err := inTenantTransaction(ctx, db, tenant, func(tx *gorm.DB) error {
		rows, err := query(tx, tenant)
		if err != nil {
			return ErrUnavailable
		}
		current := FromRows(tenant, encryption, rows)
		if input.ExpectedRevision != current.Revision {
			return ErrConflict
		}
		var storedBase string
		for _, row := range rows {
			if row.SettingKey == baseKey {
				storedBase = row.ValuePlain
				break
			}
		}
		base := ""
		if input.BaseURL != nil {
			base = *input.BaseURL
		} else if input.Provider == current.Provider {
			base = storedBase
		}
		endpoint, err := ai.NormalizeDestination(input.Provider, base)
		if err != nil {
			return ErrInvalid
		}
		if base != "" {
			base = endpoint
		}
		sameDestination := input.Provider == current.Provider && endpoint == current.EffectiveBaseURL
		model := input.Model
		if model == "" {
			model = ai.DefaultModel(input.Provider)
			if sameDestination {
				model = current.Model
			}
		}
		if err := ai.ValidateModel(input.Provider, model); err != nil || model == "" {
			return ErrInvalid
		}

		credential := input.APIKey
		ciphertext := current.keyCipher
		if credential == "" {
			if !sameDestination || current.KeyState != KeyReady {
				return ErrKeyRequired
			}
			credential = current.credential
		} else {
			ciphertext, err = pkg.Encrypt([]byte(credential), encryption)
			if err != nil {
				return ErrUnavailable
			}
		}
		if strings.Contains(model, credential) || strings.Contains(endpoint, credential) ||
			strings.Contains(input.Provider, credential) || len(ciphertext) > cipherCapacity {
			return ErrInvalid
		}

		revision, bindingCipher := current.Revision, current.bindingCipher
		if !sameDestination || model != current.Model || input.APIKey != "" {
			revision = pkg.NewUUID()
			metadata, err := json.Marshal(binding{tenant, input.Provider, endpoint, revision, sha256.Sum256(ciphertext)})
			if err != nil {
				return ErrUnavailable
			}
			bindingCipher, err = pkg.Encrypt(metadata, encryption)
			if err != nil {
				return ErrUnavailable
			}
			if len(bindingCipher) > cipherCapacity {
				return ErrInvalid
			}
			for _, field := range []struct{ key, value string }{{providerKey, input.Provider}, {modelKey, model}, {revisionKey, revision}} {
				if err := put(tx, tenant, field.key, field.value, nil); err != nil {
					return err
				}
			}
			if input.APIKey != "" {
				if err := put(tx, tenant, apiKey, "", ciphertext); err != nil {
					return err
				}
			}
			if err := put(tx, tenant, bindingKey, "", bindingCipher); err != nil {
				return err
			}
		}
		if base != storedBase {
			if err := put(tx, tenant, baseKey, base, nil); err != nil {
				return err
			}
		}
		if err := writeBatch(tx, tenant, input.BatchMode, input.BatchSize); err != nil {
			return err
		}
		saved = Snapshot{Tenant: tenant, Provider: input.Provider, Model: model, BaseURL: base,
			EffectiveBaseURL: endpoint, Revision: revision, KeyState: KeyReady, HasStoredKey: true}
		return nil
	})
	if err != nil {
		return Snapshot{}, err
	}
	return saved, nil
}

// PublishCache allows completed work to publish only into its exact configuration.
func PublishCache(ctx context.Context, db *gorm.DB, snapshot Snapshot, payload string) (bool, error) {
	if snapshot.KeyState != KeyReady || snapshot.Revision == "" {
		return false, ErrCredential
	}
	var published bool
	err := inTenantTransaction(ctx, db, snapshot.Tenant, func(tx *gorm.DB) error {
		rows, err := query(tx, snapshot.Tenant)
		if err != nil {
			return ErrUnavailable
		}
		var revision, provider, base string
		var currentKey, currentBinding []byte
		for _, row := range rows {
			switch row.SettingKey {
			case providerKey:
				provider = row.ValuePlain
			case baseKey:
				base = row.ValuePlain
			case revisionKey:
				revision = row.ValuePlain
			case apiKey:
				currentKey = row.ValueEncrypted
			case bindingKey:
				currentBinding = row.ValueEncrypted
			}
		}
		endpoint, err := ai.NormalizeDestination(provider, base)
		if err != nil || provider != snapshot.Provider || endpoint != snapshot.EffectiveBaseURL || revision != snapshot.Revision ||
			!bytes.Equal(currentKey, snapshot.keyCipher) || !bytes.Equal(currentBinding, snapshot.bindingCipher) {
			return nil
		}
		if err := put(tx, snapshot.Tenant, cacheKey, payload, nil); err != nil {
			return err
		}
		published = true
		return nil
	})
	return published && err == nil, err
}
