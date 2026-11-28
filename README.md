<div align="center">
  <img src="assets/app-icon.png" alt="tg-dlp GUI Icon" width="128" height="128" />
  <h1>tg-dlp GUI</h1>
  <p>A cross-platform graphical user interface (GUI) wrapper for <strong>tg-dlp</strong>, built with <strong>Go</strong> and <strong>Fyne</strong>.</p>

  [![Go Version](https://img.shields.io/badge/Go-1.22%2B-00ADD8?style=flat-square&logo=go)](https://go.dev/)
  [![License: MIT](https://img.shields.io/badge/License-MIT-orange.svg?style=flat-square)](https://opensource.org/licenses/MIT)
  [![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-red?style=flat-square)]()
  [![Docker](https://img.shields.io/badge/docker-%230db7ed.svg?style=flat-square&logo=docker&logoColor=white)]()
  <br>

  English | <a href="README_my.md">မြန်မာ</a>
</div>

---

## Overview

**tg-dlp GUI** provides a desktop interface for `tg-dlp`, making Telegram media downloads, metadata inspection, account management, and task configuration accessible without memorizing CLI flags.

- **Built With:** Go (Go 1.27.2) and Fyne.
- **Supported Platforms:** Linux, Windows, macOS
- **License:** Free &amp; Open Source (MIT License)

---

## Screenshots

### Main Window
![Main Window](assets/screenshots/Main_Window.png)
---
<br>

### Preparing &amp; Running Downloads
![Prepare Download](assets/screenshots/Prepaire_Download.png)
![Download Progress](assets/screenshots/Download.png)
---
<br>

### Fetch Info
![Fetch Info](assets/screenshots/Fetch_Info.png)
---
<br>

### Account Management &amp; Settings
![Manage Accounts](assets/screenshots/Manage_Accounts.png)
![Settings](assets/screenshots/Settings.png)
---
<br>

### About
![About tg-dlp GUI](assets/screenshots/About.png)
---

## Features

- **Command &amp; Download Controls:** Configure Telegram URLs (`-u`), output directories (`-d`), speed limits (`-r`), file filters (`-i`), filename templates (`-t`), concurrency workers (`--concurrency`), proxy settings (`--proxy`), and extra raw arguments.
- **Download Flags &amp; Post-Task Actions:** Toggle options such as `--skip-same`, `--overwrite`, `--takeout`, `--auto-join`, `--dry-run`, `--no-proxy`, `--skip-flood`, `--debug`, and choose post-task actions.
- **Live Progress &amp; Logs:** View real-time percentage progress, transfer speed, ETA, file size, terminal output logs, task history, and log clearing tools.
- **Metadata Inspection (`Info`):** Fetch message details including message ID, date, text, file type, file size, and file name, with one-click copy support.
- **Multi-Account &amp; Session Management:** Add accounts via QR login, switch active profiles, rename profiles, change passwords, view current account info (`WhoAmI`), clear cache, or log out.
- **Settings &amp; Binary Management:** Switch themes (e.g., Dark), open `tg-dlp` data, GUI logs, or data folders, check the `tg-dlp` version, and update `tg-dlp`.

---

## Prerequisites

- **Go** installed (Go 1.27.2+ recommended for building from source)
- **Fyne dependencies** for your operating system (C compiler / platform graphics libraries required by Fyne)
- **tg-dlp** binary available on your system or managed through the app settings

---

## Installation &amp; Building

### Build from Source

1. Clone the repository:

   ```bash
   git clone https://github.com/YawStar/tg-dlp-GUI.git
   ```
   ```bash
   cd tg-dlp-GUI
   ```

2. Download Go modules:
   ```bash
   go mod download
   ```


3. Run or build the application:
   ```bash
   go run ./cmd/tg-dlp-gui
   ```


Or build a binary:
   ```bash
   go build -ldflags="-H=windowsgui -s -w" -o dist/ ./cmd/tg-dlp-gui
   ```



Prebuilt Windows binaries and automated builds are also configured via `dist/` and `.github/workflows/build.yml`.

---

## Usage

1. Launch **tg-dlp GUI**.


2. Open **Settings** (gear icon) or **Manage Accounts** to sign in (including QR login) and verify your active account.


3. Select the desired command (such as **Download (`dl`)** or **Info (`info`)**), enter the Telegram URL, and configure optional flags or output paths.


4. Start the task and monitor progress, logs, and history from the main window.



---

## Project Structure

```text
tg-dlp GUI/
├── .github/
│   └── workflows/
│       └── build.yml
├── assets/
│   ├── app-icon.ico
│   ├── app-icon.png
│   ├── assets.go
│   └── screenshots/
│       ├── About.png
│       ├── Download.png
│       ├── Fetch_Info.png
│       ├── Main_Window.png
│       ├── Manage_Accounts.png
│       ├── Prepaire_Download.png
│       └── Settings.png
├── cmd/
│   └── tg-dlp-gui/
│       ├── main.go
│       ├── rsrc_windows_386.syso
│       └── rsrc_windows_amd64.syso
├── dist/
├── internal/
│   ├── persist/
│   ├── platform/
│   ├── progress/
│   ├── tgauth/
│   ├── tgdlp/
│   └── ui/
├── winres/
│   ├── icon_256.png
│   └── winres.json
├── go.mod
├── go.sum
├── LICENSE
└── README.md
```
---
## 💖 Support the Developer

If you find this app useful, consider supporting its development:

* ⭐ Star this repository
* 🐛 Report bugs or suggest features via [suspicious link removed]
* ❤️ [Donate](https://yawstardancebox.github.io/donate/)
* 🌍 Help with translations
---

## License

This project is licensed under the **MIT License**. See the [LICENSE](LICENSE) file for details.