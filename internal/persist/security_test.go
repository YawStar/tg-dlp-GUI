package persist

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestSaveConfigDoesNotPersistProxyCredentialsOrCustomSecrets(t *testing.T) {
	keyring.MockInit()
	configHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)
	t.Setenv("APPDATA", configHome)
	t.Setenv("HOME", configHome)

	cfg := AppConfig{
		Proxy: "http://alice:proxy-secret@127.0.0.1:8080",
		Profiles: map[string]FormProfile{
			"Download (dl)": {
				Primary: "https://example.com/path?token=query-secret",
				Extra:   "--password=cli-secret --token token-secret",
			},
		},
	}
	if err := SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	data, err := os.ReadFile(configPath())
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"proxy-secret", "query-secret", "cli-secret", "token-secret"} {
		if strings.Contains(string(data), secret) {
			t.Errorf("config.json contains secret %q", secret)
		}
	}

	loaded, ok := LoadConfig()
	if !ok {
		t.Fatal("LoadConfig returned ok=false")
	}
	if loaded.Proxy != cfg.Proxy {
		t.Fatalf("proxy round trip = %q, want %q", loaded.Proxy, cfg.Proxy)
	}
	if got := loaded.Profiles["Download (dl)"].Extra; strings.Contains(got, "cli-secret") || strings.Contains(got, "token-secret") {
		t.Fatalf("custom arguments were not redacted: %q", got)
	}
}

func TestRedactSensitiveText(t *testing.T) {
	input := "https://alice:secret@example.com/?token=abc --password=def --api-hash ghi"
	got := RedactSensitiveText(input)
	for _, secret := range []string{"secret", "abc", "def", "ghi"} {
		if strings.Contains(got, secret) {
			t.Errorf("RedactSensitiveText leaked %q in %q", secret, got)
		}
	}
}

func TestPrivateDataDirectories(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows directory access is controlled by ACLs, not Unix mode bits")
	}
	configHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)
	t.Setenv("APPDATA", configHome)
	t.Setenv("HOME", configHome)
	dir := AppDataDir()
	st, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm()&0o077 != 0 {
		t.Fatalf("app data directory permissions = %o, want no group/other access", st.Mode().Perm())
	}
	logs := LogsDir()
	st, err = os.Stat(logs)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm()&0o077 != 0 {
		t.Fatalf("logs directory permissions = %o, want no group/other access", st.Mode().Perm())
	}
}

func TestTaskLoggerRedactsSensitiveLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "task.log")
	logger := NewTaskLogger(path)
	if logger == nil {
		t.Fatal("NewTaskLogger returned nil")
	}
	logger.Line("request https://alice:proxy-secret@example.com --token token-secret")
	logger.Close()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"proxy-secret", "token-secret"} {
		if strings.Contains(string(data), secret) {
			t.Errorf("task log contains secret %q", secret)
		}
	}
}
