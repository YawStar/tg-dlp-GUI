//go:build !windows

package platform

import "fyne.io/fyne/v2"

// BringToFront asks the window to take focus. Restoring a minimized window
// is only implemented on Windows.
func BringToFront(w fyne.Window) {
	if w != nil {
		w.RequestFocus()
	}
}
