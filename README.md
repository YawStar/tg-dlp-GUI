<div align="center">
  <img src="assets/app-icon.png" alt="tg-dlp GUI Icon" width="128" height="128" />
  <h1>tg-dlp GUI</h1>
  <p>A cross-platform graphical user interface (GUI) wrapper for <strong>tg-dlp</strong>, built with <strong>Go</strong> and <strong>Fyne</strong>.</p>
  <p>Download, upload, export, backup and restore Telegram media, manage accounts and sessions, and follow every task from one window, without memorizing CLI flags.</p>

  [![Build](https://github.com/YawStar/tg-dlp-gui/actions/workflows/build.yml/badge.svg)](https://github.com/YawStar/tg-dlp-gui/actions/workflows/build.yml)
  [![Go Version](https://img.shields.io/badge/Go-1.27%2B-00ADD8?style=flat-square&logo=go)](https://go.dev/)
  [![License: MIT](https://img.shields.io/badge/License-MIT-orange.svg?style=flat-square)](LICENSE)
  [![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-red?style=flat-square)](#download)
  <br>

  English | <a href="README_my.md">မြန်မာ</a>
</div>

---

## Overview

**tg-dlp GUI** is a desktop interface for [`tg-dlp`](https://github.com/YawStar/tg-dlp). It makes Telegram media downloads, metadata inspection, account management and task configuration available without memorizing CLI flags.

- **Built with:** Go and [Fyne](https://fyne.io/)
- **Supported platforms:** Windows, macOS, Linux
- **License:** Free & Open Source (MIT)

> **Note:** the GUI runs the `tg-dlp` command line tool for most tasks, so `tg-dlp` must be installed too. See [Requirements](#requirements).

---

## Screenshots

### Main Window
<p align="center"><img src="assets/screenshots/Main_Window.png" alt="Main Window" width="720"></p>

### Preparing & Running Downloads
<p align="center">
  <img src="assets/screenshots/Prepaire_Download.png" alt="Prepare Download" width="49%">
  <img src="assets/screenshots/Download.png" alt="Download Progress" width="49%">
</p>

### Fetch Info
<p align="center"><img src="assets/screenshots/Fetch_Info.png" alt="Fetch Info" width="720"></p>

### Account Management & Settings
<p align="center">
  <img src="assets/screenshots/Manage_Accounts.png" alt="Manage Accounts" width="49%">
  <img src="assets/screenshots/Settings.png" alt="Settings" width="49%">
</p>

### About
<p align="center"><img src="assets/screenshots/About.png" alt="About tg-dlp GUI" width="480"></p>

---

## Features

- **Commands:** Download, Upload, Export, Backup, Restore, Info, Delete and Purge, plus account and session tools.
- **Command & download controls:** Telegram URL (`-u`), output directory (`-d`), speed limit (`-r`), file filter (`-i`), filename template (`-t`), concurrency workers (`--concurrency`), proxy (`--proxy`) and extra raw arguments.
- **Flags:** `--skip-same`, `--overwrite`, `--takeout`, `--auto-join`, `--dry-run`, `--no-proxy`, `--skip-flood` and `--debug` as simple checkboxes.
- **Remembers your settings:** the last used values of each command, the theme and the window size are restored on the next launch.
- **Live progress:** percentage, transfer speed, ETA, size and current file. On Windows the progress also shows on the taskbar button.
- **Logs & history:** the log is cleared automatically when a new task starts (there is also a **Clear Log** button). Every task is saved in the history window with its own log file.
- **Desktop notifications:** you get a notification when a task finishes, fails or is cancelled (not for `Info`).
- **After-task actions:** choose **Do nothing**, **Exit App**, **Shutdown**, **Sleep** or **Reboot**. The action runs only when the task succeeded (not for `Info`).
  Shutdown and Reboot show a 30-second countdown, Sleep a 10-second one. Press **Abort** to cancel or the **… Now** button to skip the wait. The choice is saved, so check it before you leave the computer.
- **Metadata inspection (`Info`):** message ID, date, text, file type, file size and file name, with one-click copy.
- **Fetch / Preview:** inspect channel information, run a non-downloading `dl --dry-run` preview, select media messages and add the selected message links to the Download queue.
- **Multi-account & sessions:** add accounts with QR login, switch the active profile, rename profiles, change the session password, see the current account (`WhoAmI`), clear the cache or log out.
- **Settings & binary management:** switch themes, open the `tg-dlp` data folder, GUI logs or data folder, check the `tg-dlp` version and update `tg-dlp`.

---

## Requirements

- **tg-dlp** (the command line tool). The GUI looks for it in this order:
  1. your system `PATH`
  2. the folder of the GUI executable
  3. the current working directory

  If it can not be found, the app shows a **"tg-dlp not found"** dialog with the download link (and, on Windows, an install command you can copy).
  Get it from the [tg-dlp releases](https://github.com/YawStar/tg-dlp/releases/latest).
- Windows 10 or newer, macOS 10.15 or newer, or a Linux desktop with X11 or Wayland.

---

## Download

You can download pre-built binaries for all supported platforms directly from the [**Releases**](https://github.com/YawStar/tg-dlp-gui/releases/latest) page. No need to build from source.

Simply go to the latest release and download the file that matches your operating system and architecture:

| Platform | Release File / Format | Details |
| :--- | :--- | :--- |
| **Windows (64-bit)** | `tg-dlp-GUI_v1.0.1_9_Windows_x64_Setup.exe`<br>`tg-dlp-GUI_v1.0.1_9_Windows_x64_Portable.zip` | Installer or Portable version. |
| **Windows (32-bit)** | `tg-dlp-GUI_v1.0.1_9_Windows_x32_Setup.exe`<br>`tg-dlp-GUI_v1.0.1_9_Windows_x32_Portable.zip` | Installer or Portable version. |
| **Linux (64-bit)** | `tg-dlp-gui_v1.0.1_9_amd64.deb`<br>`tg-dlp-GUI_v1.0.1_9_Linux_amd64_AppImage`<br>`tg-dlp-GUI_v1.0.1_9_Linux_amd64_Portable.zip` | Choose `.deb` for Debian/Ubuntu, `.AppImage` for universal Linux, or Portable zip. |
| **Linux (32-bit)** | `tg-dlp-gui_v1.0.1_9_i386.deb`<br>`tg-dlp-GUI_v1.0.1_9_Linux_i386_AppImage`<br>`tg-dlp-GUI_v1.0.1_9_Linux_i386_Portable.zip` | For older 32-bit Linux systems. |
| **macOS (Intel)** | `tg-dlp-GUI_v1.0.1_9_macOS_Intel.dmg`<br>`tg-dlp-GUI_v1.0.1_9_macOS_Intel_Portable.zip` | DMG installer or Portable zip. |
| **macOS (Apple Silicon)** | `tg-dlp-GUI_v1.0.1_9_macOS_Apple_Silicon.dmg`<br>`tg-dlp-GUI_v1.0.1_9_macOS_Apple_Silicon_Portable.zip` | For M1/M2/M3 chips. DMG or Portable zip. |

> **Note:** The builds are not code-signed. Windows SmartScreen may warn you the first time (choose **More info → Run anyway**). On macOS you may need to right-click the app and choose **Open**, or run `xattr -dr com.apple.quarantine tg-dlp-gui.app`.

---

## Build from Source

If you prefer to build the application yourself, follow the steps below.

### Prerequisites

- **Go 1.27 or newer**
- **A C compiler.** Fyne uses cgo.
  - **Windows:** [MSYS2](https://www.msys2.org/) with the `mingw-w64` GCC toolchain
  - **macOS:** Xcode Command Line Tools (`xcode-select --install`)
  - **Linux (Debian / Ubuntu):**
    ```bash
    sudo apt install gcc pkg-config libgl1-mesa-dev libwayland-dev libxkbcommon-dev \
      libx11-dev libxrandr-dev libxinerama-dev libxcursor-dev libxi-dev libxxf86vm-dev
    ```

### Run

```bash
git clone https://github.com/YawStar/tg-dlp-gui.git
cd tg-dlp-gui
go run ./cmd/tg-dlp-gui
```

### Build

Linux and macOS:

```bash
go build -ldflags="-s -w" -o dist/tg-dlp-gui ./cmd/tg-dlp-gui
```

Windows (PowerShell, no console window):

```powershell
go build -ldflags="-H=windowsgui -s -w" -o dist/tg-dlp-gui.exe ./cmd/tg-dlp-gui
```

### Windows icon and version info (optional)

The file icon, the **Details** tab information and the manifest are described in `winres/winres.json`. To include them in a local Windows build, generate the resource file with [go-winres](https://github.com/tc-hib/go-winres) first:

```powershell
go install github.com/tc-hib/go-winres@latest
cd cmd/tg-dlp-gui
go-winres make --in ../../winres/winres.json --arch amd64
cd ../..
```

The generated `*.syso` files are not committed. The GitHub Actions workflow creates them for every build.

---

## Usage

1. Launch **tg-dlp GUI**.
2. Open **Settings** (gear icon) or **Manage Accounts**, sign in (QR login is supported) and check that the right account is active.
3. Choose a command such as **Download (`dl`)** or **Info (`info`)**, paste the Telegram URL and set the optional flags and output folder.
4. Optionally pick an **After task actions** choice (for example **Exit App** or **Shutdown**).
5. Press **Start** and follow the progress and log in the main window. Past tasks are listed under **History**.

---

## Where Your Data Is Stored

| OS | Folder |
|---|---|
| Windows | `%AppData%\tg-dlp-gui\` |
| macOS | `~/Library/Application Support/tg-dlp-gui/` |
| Linux | `~/.config/tg-dlp-gui/` |

It contains `config.json` (last used values, theme, window size, after-task choice), `history.json` (task history) and `logs/` (one text log per task). Use **About → Data folder** to open it.

---

## Project Structure

```text
tg-dlp-gui/
├── .github/workflows/build.yml   # CI: builds Windows, Linux and macOS
├── assets/                       # app icon, embedded resources, screenshots
├── cmd/tg-dlp-gui/               # program entry point (main.go)
├── internal/
│   ├── platform/                 # terminal/PTY, taskbar progress, shutdown/reboot/sleep
│   ├── persist/                  # config, task history, per-task logs
│   ├── progress/                 # tg-dlp output parser, size/speed formatting
│   ├── tgdlp/                    # talks to the tg-dlp CLI (locate, accounts, whoami)
│   ├── tgauth/                   # QR login and session password
│   ├── tgcore/                   # copy of the tg-dlp packages shared with the CLI
│   └── ui/                       # Fyne windows and dialogs
├── winres/                       # Windows icon, version info and manifest (go-winres)
├── go.mod
├── go.sum
├── LICENSE
└── README.md
```

`dist/` and the generated `rsrc_windows_*.syso` files are build output and are ignored by git.

---

## Development

```bash
go vet ./...
go test ./...
```

`internal/tgcore` is a copy of the `tg-dlp` code that reads and writes sessions, the password cache and account metadata. See [`internal/tgcore/README.md`](internal/tgcore/README.md). If `tg-dlp` changes how it stores these, copy the changed files again so the GUI and the CLI stay compatible.

---

## 💖 Support the Developer

If you find this app useful, consider supporting its development:

* ⭐ Star this repository
* 🐛 Report bugs or suggest features in [Issues](https://github.com/YawStar/tg-dlp-gui/issues)
* ❤️ [Donate](https://yawstardancebox.github.io/donate/)
* 🌍 Help with translations

---

## Acknowledgements

- [tg-dlp](https://github.com/YawStar/tg-dlp), the command line tool this GUI is built around
- [Fyne](https://fyne.io/), the cross-platform GUI toolkit
- [gotd/td](https://github.com/gotd/td), the Telegram client library

---

## License

This project is licensed under the **MIT License**. See the [LICENSE](LICENSE) file for details.

---

<div align="center">

**[⬆ Back to Top](#top)**

Made with 💚 by YawHackka

</div>
