package aisettings

import (
	"bytes"
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/db/models"
	"github.com/CVF-Ecosystem/Customer-Care-Monitor/backend/pkg"
	driver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestR164ConfigurationAtomicBinding(t *testing.T) {
	dsn := os.Getenv("TEST_DB_DSN")
	parsed, err := driver.ParseDSN(dsn)
	if err != nil || parsed.Net != "tcp" || !strings.HasPrefix(parsed.Addr, "127.0.0.1:") || parsed.DBName != "r164" {
		t.Fatal("owned R164 MySQL DSN from the reviewed campaign is required")
	}
	conn, err := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: logger.Discard})
	checkConfigDB(t, err)
	sqlDB, err := conn.DB()
	checkConfigDB(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })
	checkConfigDB(t, conn.AutoMigrate(&models.Tenant{}, &models.AppSetting{}))
	ctx := context.Background()
	const encryption = "12345678901234567890123456789012"
	const firstKey = "fixture-r164-alpha-credential"
	baseA, baseB := "http://127.0.0.1:19004/v1", "http://127.0.0.1:19005/v1"

	fixture := func(t *testing.T) string {
		t.Helper()
		id := pkg.NewUUID()
		checkConfigDB(t, conn.Create(&models.Tenant{ID: id, Name: "F03 synthetic", Slug: id, Settings: "{}"}).Error)
		t.Cleanup(func() {
			checkConfigDB(t, conn.Where("tenant_id = ?", id).Delete(&models.AppSetting{}).Error)
			checkConfigDB(t, conn.Where("id = ?", id).Delete(&models.Tenant{}).Error)
		})
		return id
	}
	saveA := func(t *testing.T, tenant string) Snapshot {
		t.Helper()
		_, err := Save(ctx, conn, tenant, encryption, Input{Provider: "openai", BaseURL: &baseA, APIKey: firstKey})
		checkConfigDB(t, err)
		current, err := Read(ctx, conn, tenant, encryption)
		checkConfigDB(t, err)
		got, err := current.Credential()
		if err != nil || got != firstKey || current.Revision == "" {
			t.Fatal("first bound settings are not usable")
		}
		return current
	}
	t.Run("same_destination_preserves_ciphertext", func(t *testing.T) {
		tenant := fixture(t)
		old := saveA(t, tenant)
		normalized := "HTTP://127.0.0.1:19004/v1/"
		_, err := Save(ctx, conn, tenant, encryption, Input{Provider: "openai", BaseURL: &normalized, Model: "gpt-5-mini", ExpectedRevision: old.Revision})
		checkConfigDB(t, err)
		current, err := Read(ctx, conn, tenant, encryption)
		checkConfigDB(t, err)
		got, err := current.Credential()
		if err != nil || got != firstKey || !bytes.Equal(old.keyCipher, current.keyCipher) || bytes.Equal(old.bindingCipher, current.bindingCipher) ||
			old.Revision == current.Revision || current.Model != "gpt-5-mini" {
			t.Fatal("same-destination model edit did not preserve the exact bound ciphertext")
		}
	})
	t.Run("stale_save", func(t *testing.T) {
		tenant := fixture(t)
		old := saveA(t, tenant)
		results := make(chan error, 2)
		for _, model := range []string{"gpt-5-mini", "gpt-5-nano"} {
			go func() {
				_, err := Save(ctx, conn, tenant, encryption, Input{Provider: "openai", Model: model, ExpectedRevision: old.Revision})
				results <- err
			}()
		}
		first, second := <-results, <-results
		if !((first == nil && errors.Is(second, ErrConflict)) || (second == nil && errors.Is(first, ErrConflict))) {
			t.Fatal("competing revisions did not produce exactly one save")
		}
	})
	t.Run("rollback", func(t *testing.T) {
		tenant := fixture(t)
		old := saveA(t, tenant)
		const callback = "r164:fail-binding"
		checkConfigDB(t, conn.Callback().Create().Before("gorm:create").Register(callback, func(tx *gorm.DB) {
			if row, ok := tx.Statement.Dest.(*models.AppSetting); ok && row.SettingKey == bindingKey {
				_ = tx.AddError(ErrUnavailable)
			}
		}))
		t.Cleanup(func() { _ = conn.Callback().Create().Remove(callback) })
		_, err := Save(ctx, conn, tenant, encryption, Input{Provider: "openai", BaseURL: &baseB, APIKey: "fixture-new-secret", ExpectedRevision: old.Revision})
		if !errors.Is(err, ErrUnavailable) {
			t.Fatal("injected mid-write failure did not abort the save")
		}
		current, err := Read(ctx, conn, tenant, encryption)
		checkConfigDB(t, err)
		if old.Revision != current.Revision || old.EffectiveBaseURL != current.EffectiveBaseURL ||
			!bytes.Equal(old.keyCipher, current.keyCipher) || !bytes.Equal(old.bindingCipher, current.bindingCipher) {
			t.Fatal("mid-write rollback left mixed persisted settings")
		}
	})
	t.Run("corrupt_binding", func(t *testing.T) {
		tenant := fixture(t)
		old := saveA(t, tenant)
		swapped, err := pkg.Encrypt([]byte("fixture-swapped-r164-secret"), encryption)
		checkConfigDB(t, err)
		assertHeld := func() {
			current, err := Read(ctx, conn, tenant, encryption)
			checkConfigDB(t, err)
			if _, err := current.Credential(); !errors.Is(err, ErrCredential) || current.KeyState != KeyRebind {
				t.Fatal("inconsistent authenticated state was usable")
			}
		}
		checkConfigDB(t, put(conn, tenant, apiKey, "", swapped))
		assertHeld()
		checkConfigDB(t, put(conn, tenant, apiKey, "", old.keyCipher))
		checkConfigDB(t, put(conn, tenant, revisionKey, "wrong-revision", nil))
		assertHeld()
		checkConfigDB(t, put(conn, tenant, revisionKey, "", nil))
		assertHeld()
		checkConfigDB(t, put(conn, tenant, revisionKey, old.Revision, nil))
		checkConfigDB(t, put(conn, tenant, bindingKey, "", []byte{1, 2, 3}))
		assertHeld()
	})
	t.Run("legacy_reentry", func(t *testing.T) {
		tenant := fixture(t)
		checkConfigDB(t, put(conn, tenant, providerKey, "openai", nil))
		checkConfigDB(t, put(conn, tenant, baseKey, baseA, nil))
		checkConfigDB(t, put(conn, tenant, apiKey, firstKey, nil))
		if _, err := Save(ctx, conn, tenant, encryption, Input{Provider: "openai", APIKey: Mask}); !errors.Is(err, ErrKeyRequired) {
			t.Fatal("legacy plaintext was reused")
		}
		ciphertext, err := pkg.Encrypt([]byte(firstKey), encryption)
		checkConfigDB(t, err)
		checkConfigDB(t, put(conn, tenant, apiKey, "", ciphertext))
		if _, err := Save(ctx, conn, tenant, encryption, Input{Provider: "openai"}); !errors.Is(err, ErrKeyRequired) {
			t.Fatal("unbound legacy ciphertext was reused")
		}
		saved, err := Save(ctx, conn, tenant, encryption, Input{Provider: "openai", APIKey: firstKey})
		checkConfigDB(t, err)
		if saved.KeyState != KeyReady || saved.EffectiveBaseURL != baseA {
			t.Fatal("explicit re-entry did not bind the existing destination")
		}
	})
}

func checkConfigDB(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("synthetic settings operation failed (%T)", err)
	}
}
