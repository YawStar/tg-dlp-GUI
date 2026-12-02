package session

import (
	"bufio"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/gotd/td/session"
	"golang.org/x/crypto/argon2"
	"golang.org/x/term"

	"tg-dlp_GUI/internal/securestore"
	tgruntime "tg-dlp_GUI/internal/tgcore/runtime"
)

// EncryptedSessionStorage implements session.Storage with AES-GCM encryption.
type EncryptedSessionStorage struct {
	Path     string
	Password string
}

func (s *EncryptedSessionStorage) LoadSession(ctx context.Context) ([]byte, error) {
	data, err := os.ReadFile(s.Path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, session.ErrNotFound
		}
		return nil, err
	}
	return DecryptData(data, s.Password)
}

func (s *EncryptedSessionStorage) StoreSession(ctx context.Context, data []byte) error {
	encData, err := EncryptData(data, s.Password)
	if err != nil {
		return err
	}
	// Write to a temp file and rename: a crash in the middle of a plain
	// WriteFile would leave a truncated session and force a new login.
	tmp := s.Path + ".tmp"
	if err := os.WriteFile(tmp, encData, 0o600); err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0o600); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, s.Path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func deriveKey(password string, salt []byte) []byte {
	passwordBytes := []byte(password)
	defer wipe(passwordBytes)
	return argon2.IDKey(passwordBytes, salt, 3, 64*1024, 4, 32)
}

func wipe(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

func EncryptData(plaintext []byte, password string) ([]byte, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	key := deriveKey(password, salt)
	defer wipe(key)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return append(salt, ciphertext...), nil
}

func DecryptData(data []byte, password string) ([]byte, error) {
	if len(data) < 16 {
		return nil, fmt.Errorf("invalid encrypted data")
	}
	salt := data[:16]
	ciphertext := data[16:]

	key := deriveKey(password, salt)
	defer wipe(key)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}
	nonce := ciphertext[:nonceSize]
	ciphertext = ciphertext[nonceSize:]

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("incorrect password or corrupted file")
	}
	return plaintext, nil
}

// PromptPassword reads a password without echo.
func PromptPassword(prompt string) string {
	fmt.Print(prompt)
	bytePassword, err := term.ReadPassword(int(syscall.Stdin))
	if err != nil {
		reader := bufio.NewReader(os.Stdin)
		text, _ := reader.ReadString('\n')
		return strings.TrimSpace(text)
	}
	fmt.Println()
	return string(bytePassword)
}

// ---------- Password cache ----------
// Passwords are stored in the operating system credential vault, never in a
// Base64/plaintext file. The old .cache file is read only for one-time migration.
type cachedPassword struct {
	Password  string    `json:"password"`
	ExpiresAt time.Time `json:"expires_at"`
}

const cacheKeyPrefix = "session-cache:"

func cacheFilePath(sessionPath string) string { return sessionPath + ".cache" }

func secretKey(prefix, sessionPath string) string {
	abs, err := filepath.Abs(sessionPath)
	if err == nil {
		sessionPath = filepath.Clean(abs)
	}
	if runtime.GOOS == "windows" {
		sessionPath = strings.ToLower(sessionPath)
	}
	sum := sha256.Sum256([]byte(sessionPath))
	return prefix + hex.EncodeToString(sum[:])
}

func decodeCachedPassword(data []byte) (cachedPassword, error) {
	var cache cachedPassword
	if err := json.Unmarshal(data, &cache); err != nil {
		return cachedPassword{}, err
	}
	if cache.Password == "" || cache.ExpiresAt.IsZero() {
		return cachedPassword{}, fmt.Errorf("invalid password cache")
	}
	return cache, nil
}

// SavePasswordToCache stores the session password in the OS credential vault.
// If the vault is unavailable, it fails closed and does not create a file.
func SavePasswordToCache(sessionPath, password string, duration time.Duration) error {
	if password == "" || duration <= 0 {
		return fmt.Errorf("invalid password cache request")
	}
	cache := cachedPassword{Password: password, ExpiresAt: time.Now().Add(duration)}
	data, err := json.Marshal(cache)
	if err != nil {
		return err
	}
	defer wipe(data)
	err = securestore.Set(secretKey(cacheKeyPrefix, sessionPath), string(data))
	// Remove any old Base64 cache even when the OS vault is unavailable.
	_ = os.Remove(cacheFilePath(sessionPath))
	if err != nil {
		tgruntime.DebugLog("⚠ OS credential vault could not save the session password: %v", err)
		return err
	}
	tgruntime.DebugLog("✅ Session password saved in the OS credential vault (expires: %v)", cache.ExpiresAt.Format("15:04:05"))
	return nil
}

func LoadPasswordFromCache(sessionPath string) (string, bool) {
	key := secretKey(cacheKeyPrefix, sessionPath)
	value, err := securestore.Get(key)
	if err == nil {
		data := []byte(value)
		defer wipe(data)
		cache, parseErr := decodeCachedPassword(data)
		if parseErr != nil || !time.Now().Before(cache.ExpiresAt) {
			_ = securestore.Delete(key)
			return "", false
		}
		return cache.Password, true
	}
	if !errors.Is(err, securestore.ErrNotFound) {
		// Do not fall back to an insecure file when the vault is unavailable.
		_ = os.Remove(cacheFilePath(sessionPath))
		tgruntime.DebugLog("⚠ OS credential vault is unavailable; password cache was not read")
		return "", false
	}

	// One-time migration of the old Base64-encoded JSON cache. Base64 is not
	// encryption, so the plaintext file is removed after this migration attempt.
	cachePath := cacheFilePath(sessionPath)
	legacy, readErr := os.ReadFile(cachePath)
	if readErr != nil {
		return "", false
	}
	decoded, decodeErr := base64.StdEncoding.DecodeString(string(legacy))
	if decodeErr != nil {
		_ = os.Remove(cachePath)
		return "", false
	}
	cache, parseErr := decodeCachedPassword(decoded)
	if parseErr != nil || !time.Now().Before(cache.ExpiresAt) {
		_ = os.Remove(cachePath)
		return "", false
	}
	if setErr := securestore.Set(key, string(decoded)); setErr != nil {
		_ = os.Remove(cachePath)
		tgruntime.DebugLog("⚠ Legacy password cache removed because the OS credential vault is unavailable")
		return "", false
	}
	_ = os.Remove(cachePath)
	tgruntime.DebugLog("✅ Legacy password cache migrated to the OS credential vault")
	return cache.Password, true
}

func ClearPasswordCache(sessionPath string) {
	_ = securestore.Delete(secretKey(cacheKeyPrefix, sessionPath))
	_ = os.Remove(cacheFilePath(sessionPath))
}

// MovePasswordCache follows an account when its session file is renamed.
func MovePasswordCache(oldPath, newPath string) error {
	oldKey := secretKey(cacheKeyPrefix, oldPath)
	value, err := securestore.Get(oldKey)
	if errors.Is(err, securestore.ErrNotFound) {
		return nil
	}
	if err != nil {
		// Account rename must remain usable even if the OS vault is locked.
		tgruntime.DebugLog("⚠ Could not access the remembered password while renaming an account")
		return nil
	}
	newKey := secretKey(cacheKeyPrefix, newPath)
	if err := securestore.Set(newKey, value); err != nil {
		tgruntime.DebugLog("⚠ Could not move the remembered password to the renamed account")
		return nil
	}
	_ = securestore.Delete(oldKey)
	return nil
}

// ---------- Pre-set session password ----------
//
// Compatibility helpers for the CLI's pre-set session password flow. New
// values are stored in the OS credential vault; the old Base64 .newpass file
// is read once for backward compatibility and removed immediately.

func pendingPasswordPath(sessionPath string) string {
	return sessionPath + ".newpass"
}

func pendingSecretKey(sessionPath string) string {
	return secretKey("pending-session-password:", sessionPath)
}

func SavePendingPassword(sessionPath, password string) error {
	if password == "" {
		return fmt.Errorf("empty pending session password")
	}
	err := securestore.Set(pendingSecretKey(sessionPath), password)
	_ = os.Remove(pendingPasswordPath(sessionPath))
	return err
}

func LoadPendingPassword(sessionPath string) (string, bool) {
	key := pendingSecretKey(sessionPath)
	if pw, err := securestore.Get(key); err == nil {
		_ = securestore.Delete(key) // pending password is single-use
		return pw, pw != ""
	} else if !errors.Is(err, securestore.ErrNotFound) {
		tgruntime.DebugLog("⚠ OS credential vault unavailable while reading a pending password; checking one-time legacy file")
	}

	// Compatibility with a pending password created by the CLI's older file format.
	raw, err := os.ReadFile(pendingPasswordPath(sessionPath))
	if err != nil {
		return "", false
	}
	defer os.Remove(pendingPasswordPath(sessionPath))
	pw, err := base64.StdEncoding.DecodeString(string(raw))
	if err != nil || len(pw) == 0 {
		return "", false
	}
	defer wipe(pw)
	return string(pw), true
}

func ClearPendingPassword(sessionPath string) {
	_ = securestore.Delete(pendingSecretKey(sessionPath))
	_ = os.Remove(pendingPasswordPath(sessionPath))
}
