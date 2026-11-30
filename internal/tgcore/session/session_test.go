package session

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/zalando/go-keyring"
)

func TestEncryptDecrypt(t *testing.T) {
	plain := []byte("hello tg-dlp")
	enc, err := EncryptData(plain, "secret")
	if err != nil {
		t.Fatal(err)
	}
	dec, err := DecryptData(enc, "secret")
	if err != nil {
		t.Fatal(err)
	}
	if string(dec) != string(plain) {
		t.Errorf("got %q, want %q", dec, plain)
	}
}

func TestDecryptWrongPassword(t *testing.T) {
	enc, _ := EncryptData([]byte("data"), "correct")
	if _, err := DecryptData(enc, "wrong"); err == nil {
		t.Error("expected error with wrong password")
	}
}

func TestDecryptCorrupted(t *testing.T) {
	if _, err := DecryptData([]byte("short"), "pw"); err == nil {
		t.Error("expected error with corrupted data")
	}
}
func TestPasswordCacheUsesOSKeyring(t *testing.T) {
	keyring.MockInit()
	path := filepath.Join(t.TempDir(), "session.enc")

	if err := SavePasswordToCache(path, "session-secret", time.Hour); err != nil {
		t.Fatalf("SavePasswordToCache: %v", err)
	}
	if _, err := os.Stat(path + ".cache"); !os.IsNotExist(err) {
		t.Fatalf("plaintext cache file should not exist, stat err = %v", err)
	}
	got, ok := LoadPasswordFromCache(path)
	if !ok || got != "session-secret" {
		t.Fatalf("LoadPasswordFromCache = (%q, %v), want session-secret, true", got, ok)
	}
	ClearPasswordCache(path)
	if _, ok := LoadPasswordFromCache(path); ok {
		t.Fatal("password cache should be cleared")
	}
}

func TestPendingPasswordIsSingleUse(t *testing.T) {
	keyring.MockInit()
	path := filepath.Join(t.TempDir(), "session.enc")
	if err := SavePendingPassword(path, "pending-secret"); err != nil {
		t.Fatalf("SavePendingPassword: %v", err)
	}
	if _, err := os.Stat(path + ".newpass"); !os.IsNotExist(err) {
		t.Fatalf("pending password file should not exist, stat err = %v", err)
	}
	got, ok := LoadPendingPassword(path)
	if !ok || got != "pending-secret" {
		t.Fatalf("LoadPendingPassword = (%q, %v), want pending-secret, true", got, ok)
	}
	if _, ok := LoadPendingPassword(path); ok {
		t.Fatal("pending password should only be readable once")
	}
}

func TestLegacyPasswordCacheMigratesToKeyring(t *testing.T) {
	keyring.MockInit()
	path := filepath.Join(t.TempDir(), "session.enc")
	legacy := cachedPassword{Password: "legacy-secret", ExpiresAt: time.Now().Add(time.Hour)}
	data, err := json.Marshal(legacy)
	if err != nil {
		t.Fatal(err)
	}
	encoded := base64.StdEncoding.EncodeToString(data)
	if err := os.WriteFile(path+".cache", []byte(encoded), 0o600); err != nil {
		t.Fatal(err)
	}

	got, ok := LoadPasswordFromCache(path)
	if !ok || got != "legacy-secret" {
		t.Fatalf("LoadPasswordFromCache = (%q, %v), want legacy-secret, true", got, ok)
	}
	if _, err := os.Stat(path + ".cache"); !os.IsNotExist(err) {
		t.Fatalf("legacy plaintext cache should be removed, stat err = %v", err)
	}
	got, ok = LoadPasswordFromCache(path)
	if !ok || got != "legacy-secret" {
		t.Fatalf("migrated cache = (%q, %v), want legacy-secret, true", got, ok)
	}
}
