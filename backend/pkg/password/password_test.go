package password

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestF07PasswordByteBoundary(t *testing.T) {
	const prefix = "F07Fixture9"
	for _, tc := range []struct {
		name  string
		value string
		bytes int
	}{
		{"ascii_72", prefix + strings.Repeat("a", 72-len(prefix)), 72},
		{"ascii_73", prefix + strings.Repeat("a", 73-len(prefix)), 73},
		{"utf8_72", prefix + strings.Repeat("é", 30) + "x", 72},
		{"utf8_73", prefix + strings.Repeat("é", 30) + "xy", 73},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fail := func(message string) {
				fmt.Printf("F07-DIAG %s PASSWORD_BOUNDARY\n", tc.name)
				t.Fatal(message)
			}
			if len(tc.value) != tc.bytes {
				fail("invalid synthetic fixture byte count")
			}
			validationErr := ValidateComplexity(tc.value)
			hash, hashErr := Hash(tc.value)
			valid, verified := 0, 0
			if tc.bytes == 72 {
				if validationErr != nil || hashErr != nil {
					fail("valid 72-byte password was rejected")
				}
				changed := tc.value[:len(tc.value)-1] + "z"
				if bcrypt.CompareHashAndPassword([]byte(hash), []byte(tc.value)) != nil ||
					bcrypt.CompareHashAndPassword([]byte(hash), []byte(changed)) == nil {
					fail("bcrypt did not distinguish the complete 72-byte password")
				}
				valid, verified = 1, 1
			} else if validationErr == nil || !errors.Is(hashErr, bcrypt.ErrPasswordTooLong) || hash != "" {
				fail("73-byte password did not fail without a usable hash")
			}
			fmt.Printf("F07-PASSWORD %s %d %d %d\n", tc.name, len(tc.value), valid, verified)
		})
	}
}

func TestValidateComplexity(t *testing.T) {
	cases := []struct {
		name    string
		pw      string
		wantErr bool
	}{
		{"đủ điều kiện", "MatKhau123", false},
		{"ngắn hơn 8 ký tự", "Abc123", true},
		{"thiếu chữ hoa", "matkhau123", true},
		{"thiếu chữ số", "MatKhauDai", true},
		{"rỗng", "", true},
		{"đúng 8 ký tự", "Abcdefg1", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateComplexity(tc.pw)
			if tc.wantErr && err == nil {
				t.Fatalf("ValidateComplexity(%q) = nil, muốn có lỗi", tc.pw)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("ValidateComplexity(%q) = %v, muốn nil", tc.pw, err)
			}
		})
	}
}

func TestHash(t *testing.T) {
	const pw = "MatKhau123"
	h, err := Hash(pw)
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if !strings.HasPrefix(h, "$2a$") {
		t.Fatalf("hash = %q, muốn tiền tố $2a$", h)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(h), []byte(pw)); err != nil {
		t.Fatalf("hash không khớp mật khẩu gốc: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(h), []byte("SaiMatKhau1")); err == nil {
		t.Fatal("hash khớp cả mật khẩu sai")
	}
}

// Hash sinh từ htpasswd -bnBC 10 rồi đổi nhãn $2y sang $2a, đúng cách mà
// scripts/reset-password.sh làm cho bản cài cũ.
func TestHashTuHtpasswdVanDungDuoc(t *testing.T) {
	const (
		pw   = "TestDocs123"
		hash = "$2a$10$tgAl1DMdPVxACaG5QHI7GeAQQtomIIxDayOfulQXZhY6.RRouXEjm"
	)
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)); err != nil {
		t.Fatalf("hash từ htpasswd không dùng được: %v", err)
	}
}
