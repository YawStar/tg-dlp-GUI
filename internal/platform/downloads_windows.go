//go:build windows

package platform

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// DefaultDownloadDir returns the current user's Downloads folder. The Windows
// "known folder" is used first, so a Downloads folder the user moved to another
// drive or to OneDrive is honoured; %USERPROFILE%\Downloads is the fallback.
func DefaultDownloadDir() string {
	if dir, err := windows.KnownFolderPath(windows.FOLDERID_Downloads, windows.KF_FLAG_DEFAULT); err == nil && dir != "" {
		return filepath.Clean(dir)
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, "Downloads")
	}
	return "downloads"
}
