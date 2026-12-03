// Package persist stores the GUI's own data on disk: last used form values
// (config.json), the task history (history.json) and one log file per task.

package persist

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"tg-dlp_GUI/internal/securestore"
)

// FormProfile holds the form values of ONE command (the entries are shared
// between commands in the UI, so each command remembers its own values).
type FormProfile struct {
	Primary     string          `json:"primary"`
	Secondary   string          `json:"secondary"`
	Tertiary    string          `json:"tertiary"`
	Quaternary  string          `json:"quaternary"`
	Template    string          `json:"template,omitempty"`
	Concurrency string          `json:"concurrency"`
	Extra       string          `json:"extra"`
	Checks      map[string]bool `json:"checks,omitempty"`
}

type AppConfig struct {
	Version      int    `json:"version"`
	Command      string `json:"command"`
	Theme        string `json:"theme"` // "dark" | "light"
	Proxy        string `json:"proxy"`
	ProxyHasAuth bool   `json:"proxy_has_auth,omitempty"`
	// ProxyAuthUnavailable is runtime-only; credentials were stored in the
	// OS vault but could not be retrieved on this machine/session.
	ProxyAuthUnavailable bool                   `json:"-"`
	Global               map[string]bool        `json:"global,omitempty"` // noProxy, skipFlood, debug
	Profiles             map[string]FormProfile `json:"profiles"`
	WinW                 float32                `json:"win_w,omitempty"`
	WinH                 float32                `json:"win_h,omitempty"`
	// AfterTask is what to do when a task succeeds ("Do nothing", "Shutdown", ...).
	AfterTask string `json:"after_task,omitempty"`
	// AutoRetry is how many times a failed queue task is retried automatically
	// before the "Task Failed" prompt is shown (0 = off).
	AutoRetry int `json:"auto_retry,omitempty"`
}

func configPath() string { return filepath.Join(AppDataDir(), "config.json") }

// LoadConfig returns ok=false when there is no (valid) config yet.
func LoadConfig() (AppConfig, bool) {
	var c AppConfig
	b, err := os.ReadFile(configPath())
	if err != nil {
		return AppConfig{Profiles: map[string]FormProfile{}}, false
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return AppConfig{Profiles: map[string]FormProfile{}}, false
	}
	if c.Profiles == nil {
		c.Profiles = map[string]FormProfile{}
	}

	// Migrate older config.json files that stored proxy userinfo inline.
	if stored, hasAuth, err := stripProxyUserInfo(c.Proxy); err == nil && hasAuth {
		fullProxy := c.Proxy
		c.Proxy = stored
		c.ProxyHasAuth = true
		if vaultErr := securestore.Set("proxy-url", fullProxy); vaultErr != nil {
			c.ProxyHasAuth = false
			c.ProxyAuthUnavailable = true
		}
	} else if c.ProxyHasAuth {
		if fullProxy, vaultErr := securestore.Get("proxy-url"); vaultErr == nil {
			c.Proxy = fullProxy
		} else {
			c.ProxyAuthUnavailable = true
		}
	}

	// Re-save on load to migrate/redact any older plaintext profile fields.
	_ = SaveConfig(c)
	return c, true
}

func stripProxyUserInfo(raw string) (string, bool, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return raw, false, nil
	}
	candidate := trimmed
	if !strings.Contains(candidate, "://") && !strings.HasPrefix(candidate, "//") {
		candidate = "//" + candidate
	}
	u, err := url.Parse(candidate)
	if err != nil {
		return "", false, err
	}
	if u.User == nil {
		return raw, false, nil
	}
	u.User = nil
	clean := u.String()
	if !strings.Contains(trimmed, "://") {
		clean = strings.TrimPrefix(clean, "//")
	}
	return clean, true, nil
}

func SaveConfig(c AppConfig) error {
	c.Version = 1
	var vaultErr error
	if sanitized, hasAuth, err := stripProxyUserInfo(c.Proxy); err != nil {
		return fmt.Errorf("invalid proxy URL: %w", err)
	} else if hasAuth {
		// Never write proxy credentials into config.json. If the OS vault is
		// unavailable, save only the sanitized URL and report the vault error.
		vaultErr = securestore.Set("proxy-url", c.Proxy)
		c.Proxy = sanitized
		c.ProxyHasAuth = true
	} else if !c.ProxyHasAuth {
		_ = securestore.Delete("proxy-url")
	}

	// Custom arguments are user-controlled and may contain credentials.
	// Persist a redacted copy; the in-memory form remains unchanged.
	stored := c
	stored.Profiles = make(map[string]FormProfile, len(c.Profiles))
	for name, profile := range c.Profiles {
		profile.Primary = RedactSensitiveText(profile.Primary)
		profile.Secondary = RedactSensitiveText(profile.Secondary)
		profile.Tertiary = RedactSensitiveText(profile.Tertiary)
		profile.Quaternary = RedactSensitiveText(profile.Quaternary)
		profile.Template = RedactSensitiveText(profile.Template)
		profile.Extra = RedactSensitiveText(profile.Extra)
		stored.Profiles[name] = profile
	}

	b, err := json.MarshalIndent(stored, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFileAtomic(configPath(), b); err != nil {
		return err
	}
	return vaultErr
}
