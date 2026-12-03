//go:build !windows

package platform

import (
	"os"
	"path/filepath"
)

// DefaultDownloadDir returns ~/Downloads, or a relative "downloads" folder when
// the home directory cannot be determined.
func DefaultDownloadDir() string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, "Downloads")
	}
	return "downloads"
}
