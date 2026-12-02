package ui

import (
	"fmt"
	"net/url"
	"os/exec"
	"runtime"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const (
	tgDlpReleasesURL = "https://github.com/YawStar/tg-dlp/releases/latest"
	tgDlpInstallPS   = "irm https://raw.githubusercontent.com/YawStar/tg-dlp/main/install.ps1 | iex"
)

var notFoundDialogOpen atomic.Bool

// showTgDlpNotFoundDialog tells the user tg-dlp is missing and how to get it.
// Must be called on the UI thread (inside fyne.Do when called from a goroutine).
func showTgDlpNotFoundDialog(w fyne.Window) {
	// Several startup checks can fail at once; show only one dialog.
	if !notFoundDialogOpen.CompareAndSwap(false, true) {
		return
	}

	msg := widget.NewLabel("tg-dlp was not found in PATH or in the application folder.\nInstall it, then restart this app.")
	msg.Wrapping = fyne.TextWrapWord

	items := []fyne.CanvasObject{msg}

	if u, err := url.Parse(tgDlpReleasesURL); err == nil {
		items = append(items, widget.NewHyperlink("Download tg-dlp (GitHub Releases)", u))
	}

	if runtime.GOOS == "windows" {
		psLbl := widget.NewLabel("Or run this in PowerShell:")
		psEntry := widget.NewEntry()
		psEntry.SetText(tgDlpInstallPS)
		// Keep it selectable/copyable but not editable.
		psEntry.OnChanged = func(t string) {
			if t != tgDlpInstallPS {
				psEntry.SetText(tgDlpInstallPS)
			}
		}

		copyBtn := widget.NewButtonWithIcon("Copy command", theme.ContentCopyIcon(), func() {
			w.Clipboard().SetContent(tgDlpInstallPS)
		})

		runBtn := widget.NewButton("Run command", func() {
			dialog.ShowConfirm(
				"Install tg-dlp?",
				"This will open PowerShell and download and execute the installer script from the official YawStar/tg-dlp GitHub repository. Only continue if you trust this source.\n\nDo you want to continue?",
				func(confirmed bool) {
					if !confirmed {
						return
					}

					// Keep the PowerShell window open so the user can review the
					// installation output and any error messages.
					cmd := exec.Command("powershell.exe", "-NoProfile", "-NoExit", "-Command", tgDlpInstallPS)
					if err := cmd.Start(); err != nil {
						dialog.ShowError(fmt.Errorf("could not start PowerShell: %w", err), w)
					}
				},
				w,
			)
		})

		actions := container.NewHBox(copyBtn, runBtn)
		items = append(items, psLbl, psEntry, actions)
	}

	d := dialog.NewCustom("tg-dlp not found", "OK", container.NewVBox(items...), w)
	d.SetOnClosed(func() { notFoundDialogOpen.Store(false) })
	d.Resize(fyne.NewSize(620, 290))
	d.Show()
}
