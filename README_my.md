<div align="center">
  <img src="assets/app-icon.png" alt="tg-dlp GUI Icon" width="128" height="128" />
  <h1>tg-dlp GUI</h1>
  <p><strong>tg-dlp</strong> အတွက် <strong>Go</strong> နှင့် <strong>Fyne</strong> ဖြင့် ရေးသားထားသော Windows၊ macOS၊ Linux သုံးမျိုးလုံးတွင် အသုံးပြုနိုင်သည့် ဂရပ်ဖစ် (GUI) အပလီကေးရှင်း။</p>
  <p><strong>tg-dlp</strong> CLI flag များကို အလွတ်မမှတ်ဘဲ Telegram မီဒီယာများကို download၊ upload၊ export၊ backup၊ restore လုပ်နိုင်ပြီး account နှင့် session များကို စီမံကာ task တိုင်းကို window တစ်ခုတည်းမှ ကြည့်ရှုနိုင်ပါသည်။</p>

  [![Build](https://github.com/YawStar/tg-dlp-gui/actions/workflows/build.yml/badge.svg)](https://github.com/YawStar/tg-dlp-gui/actions/workflows/build.yml)
  [![Go Version](https://img.shields.io/badge/Go-1.27%2B-00ADD8?style=flat-square&logo=go)](https://go.dev/)
  [![License: MIT](https://img.shields.io/badge/License-MIT-orange.svg?style=flat-square)](LICENSE)
  [![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-red?style=flat-square)](#download-လုပ်ရန်)
  <br>

  <a href="README.md">English</a> | မြန်မာ
</div>

---

## အကျဉ်းချုပ်

**tg-dlp GUI** သည် [`tg-dlp`](https://github.com/YawStar/tg-dlp) အတွက် desktop အင်တာဖေ့စ် ဖြစ်ပါသည်။ Telegram မီဒီယာ download လုပ်ခြင်း၊ metadata စစ်ဆေးခြင်း၊ account စီမံခြင်းနှင့် task ပြင်ဆင်ခြင်းတို့ကို CLI flag များ မှတ်ထားစရာမလိုဘဲ လုပ်ဆောင်နိုင်စေပါသည်။

- **ရေးသားထားသည့် နည်းပညာ:** Go နှင့် [Fyne](https://fyne.io/)
- **ထောက်ပံ့သော platform များ:** Windows၊ macOS၊ Linux
- **လိုင်စင်:** အခမဲ့ & Open Source (MIT)

> **မှတ်ချက်:** GUI သည် task အများစုအတွက် `tg-dlp` command line tool ကို ခေါ်သုံးသည့်အတွက် `tg-dlp` ကိုလည်း ထည့်သွင်းထားရပါမည်။ [လိုအပ်ချက်များ](#လိုအပ်ချက်များ) ကို ကြည့်ပါ။

---

## Screenshot များ

### Main Window
<p align="center"><img src="assets/screenshots/Main_Window.png" alt="Main Window" width="720"></p>

### Info ထုတ်ယူခြင်း
<p align="center"><img src="assets/screenshots/Fetch_Info.png" alt="Fetch Info" width="720"></p>

### Download ပြင်ဆင်ခြင်းနှင့် လုပ်ဆောင်ခြင်း
<p align="center">
  <img src="assets/screenshots/Prepering_Download.png" alt="Prepare Download" width="49%">
  <img src="assets/screenshots/Downloading.png" alt="Download Progress" width="49%">
</p>

### လုပ်ငန်းပြီးဆုံးလျှင်
<p align="center"><img src="assets/screenshots/After_Task.png" alt="Fetch Info" width="720"></p>

### Account စီမံခြင်းနှင့် Settings
<p align="center">
  <img src="assets/screenshots/Manage_Accounts.png" alt="Manage Accounts" width="49%">
  <img src="assets/screenshots/Settings.png" alt="Settings" width="49%">
</p>

### App အကြောင်း
<p align="center"><img src="assets/screenshots/About.png" alt="About tg-dlp GUI" width="480"></p>

---

## လုပ်ဆောင်ချက်များ

- **Command များ:** Download၊ Upload၊ Export၊ Backup၊ Restore၊ Info၊ Delete၊ Purge နှင့် account၊ session ကိရိယာများ။
- **Command နှင့် download ထိန်းချုပ်မှု:** Telegram URL (`-u`)၊ output directory (`-d`)၊ speed limit (`-r`)၊ file filter (`-i`)၊ filename template (`-t`)၊ concurrency worker (`--concurrency`)၊ proxy (`--proxy`) နှင့် ထပ်တိုး raw argument များ။
- **Flag များ:** `--skip-same`၊ `--overwrite`၊ `--takeout`၊ `--auto-join`၊ `--dry-run`၊ `--no-proxy`၊ `--skip-flood`၊ `--debug` တို့ကို checkbox ဖြင့် အလွယ်တကူ ရွေးနိုင်ခြင်း။
- **ထည့်ထားသည်များကို မှတ်ထားခြင်း:** command တစ်ခုချင်းစီ၏ နောက်ဆုံးသုံးခဲ့သော တန်ဖိုးများ၊ theme နှင့် window အရွယ်အစားကို နောက်တစ်ကြိမ် ဖွင့်ချိန်တွင် ပြန်ထားပေးခြင်း။
- **တိုက်ရိုက် progress:** ရာခိုင်နှုန်း၊ transfer speed၊ ETA၊ ဖိုင်အရွယ်အစားနှင့် လက်ရှိဖိုင်။ Windows တွင် taskbar ခလုတ်ပေါ်မှာလည်း progress ပြပါသည်။
- **Log နှင့် history:** task အသစ်စတိုင်း log ကို အလိုအလျောက် ရှင်းပေးပါသည် (**Clear Log** ခလုတ်လည်း ရှိသည်)။ task တိုင်းကို ကိုယ်ပိုင် log ဖိုင်နှင့်အတူ history window တွင် သိမ်းထားပါသည်။
- **Desktop notification:** task ပြီးဆုံးခြင်း၊ မအောင်မြင်ခြင်း သို့မဟုတ် ဖျက်သိမ်းခြင်း ဖြစ်သည့်အခါ notification ပြပါသည် (`Info` အတွက် မပြပါ)။
- **Task ပြီးနောက် လုပ်ဆောင်ချက် (After task actions):** **Do nothing**၊ **Exit App**၊ **Shutdown**၊ **Sleep**၊ **Reboot** တို့ထဲမှ ရွေးနိုင်ပါသည်။ task အောင်မြင်မှသာ အလုပ်လုပ်ပါသည် (`Info` အတွက် မလုပ်ပါ)။
  Shutdown နှင့် Reboot တွင် စက္ကန့် ၃၀၊ Sleep တွင် စက္ကန့် ၁၀ countdown ပြပါသည်။ **Abort** ဖြင့် ပယ်ဖျက်နိုင်ပြီး **… Now** ခလုတ်ဖြင့် စောင့်ခြင်းမရှိဘဲ ချက်ချင်းလုပ်နိုင်ပါသည်။ ရွေးထားသည့်အရာကို မှတ်ထားသည့်အတွက် ကွန်ပျူတာမှ မထွက်ခွာမီ ပြန်စစ်ပါ။
- **Metadata စစ်ဆေးခြင်း (`Info`):** message ID၊ ရက်စွဲ၊ စာသား၊ ဖိုင်အမျိုးအစား၊ ဖိုင်အရွယ်အစားနှင့် ဖိုင်အမည်ကို တစ်ချက်နှိပ်ရုံဖြင့် copy ကူးနိုင်ခြင်း။
- **Account အများအပြားနှင့် session စီမံခြင်း:** QR login ဖြင့် account ထည့်ခြင်း၊ active profile ပြောင်းခြင်း၊ profile နာမည်ပြောင်းခြင်း၊ session password ပြောင်းခြင်း၊ လက်ရှိ account ကြည့်ခြင်း (`WhoAmI`)၊ cache ရှင်းခြင်း၊ logout လုပ်ခြင်း။
- **Settings နှင့် binary စီမံခြင်း:** theme ပြောင်းခြင်း၊ `tg-dlp` data folder၊ GUI log နှင့် data folder ဖွင့်ခြင်း၊ `tg-dlp` ဗားရှင်းစစ်ခြင်းနှင့် `tg-dlp` ကို update လုပ်ခြင်း။

---

## လိုအပ်ချက်များ

- [tg-dlp](https://github.com/YawStar/tg-dlp) (command line tool)။ GUI သည် အောက်ပါအစီအစဉ်အတိုင်း ရှာပါသည်။
  1. စနစ်၏ `PATH`
  2. GUI exe ရှိသည့် folder
  3. လက်ရှိ working directory

  မတွေ့ပါက **"tg-dlp not found"** dialog ပေါ်လာပြီး download လင့်ခ်ကို ပြပါသည် (Windows တွင် copy ကူးနိုင်သည့် install command ပါ ပါသည်)။
  [tg-dlp releases](https://github.com/YawStar/tg-dlp/releases/latest) တွင် ရယူနိုင်ပါသည်။
- Windows 10 နှင့်အထက်၊ macOS 10.15 နှင့်အထက်၊ သို့မဟုတ် X11 / Wayland ပါသော Linux desktop။

---

## Download လုပ်ရန်

Platform အားလုံးအတွက် build များကို push လုပ်တိုင်း GitHub Actions က ဖန်တီးပေးပါသည်။ [**Actions** tab](https://github.com/YawStar/tg-dlp-gui/actions/workflows/build.yml) ကိုဖွင့်ပြီး နောက်ဆုံး အောင်မြင်သော run ကိုရွေးကာ သင့်စနစ်နှင့်ကိုက်သည့် artifact ကို download လုပ်ပါ။

| Platform | Artifact | ပါဝင်သည်များ |
|---|---|---|
| Windows 64-bit | `windows-amd64` | `tg-dlp-gui-windows-amd64.exe` |
| Windows 32-bit | `windows-386` | `tg-dlp-gui-windows-386.exe` |
| Linux 64-bit | `linux-amd64` | binary၊ `app-icon.png`၊ `tg-dlp-gui.desktop` |
| Linux 32-bit | `linux-386` | binary၊ `app-icon.png`၊ `tg-dlp-gui.desktop` |
| macOS Intel | `darwin-amd64` | `tg-dlp-gui-macos-amd64.zip` (`.app`) |
| macOS Apple Silicon | `darwin-arm64` | `tg-dlp-gui-macos-arm64.zip` (`.app`) |

> Artifact များကို ၁၄ ရက်သာ သိမ်းထားပါသည်။
>
> Build များကို code-sign မလုပ်ထားပါ။ Windows SmartScreen က ပထမဆုံးအကြိမ် သတိပေးနိုင်ပါသည် (**More info → Run anyway** ကိုရွေးပါ)။ macOS တွင် app ပေါ်ကို right-click နှိပ်ပြီး **Open** ကိုရွေးရန် လိုနိုင်သည်၊ သို့မဟုတ် `xattr -dr com.apple.quarantine tg-dlp-gui.app` ကို run ပါ။

---

## Source မှ Build လုပ်ရန်

### ကြိုတင်လိုအပ်ချက်များ

- **Go 1.27 သို့မဟုတ် ထို့ထက်မြင့်သည့် ဗားရှင်း**
- **C compiler** (Fyne သည် cgo ကို သုံးသည်)
  - **Windows:** [MSYS2](https://www.msys2.org/) နှင့် `mingw-w64` GCC toolchain
  - **macOS:** Xcode Command Line Tools (`xcode-select --install`)
  - **Linux (Debian / Ubuntu):**
    ```bash
    sudo apt install gcc pkg-config libgl1-mesa-dev libwayland-dev libxkbcommon-dev \
      libx11-dev libxrandr-dev libxinerama-dev libxcursor-dev libxi-dev libxxf86vm-dev
    ```

### Run လုပ်ရန်

```bash
git clone https://github.com/YawStar/tg-dlp-gui.git
cd tg-dlp-gui
go run ./cmd/tg-dlp-gui
```

### Build လုပ်ရန်

Linux နှင့် macOS:

```bash
go build -ldflags="-s -w" -o dist/tg-dlp-gui ./cmd/tg-dlp-gui
```

Windows (PowerShell၊ console window မပါ):

```powershell
go build -ldflags="-H=windowsgui -s -w" -o dist/tg-dlp-gui.exe ./cmd/tg-dlp-gui
```

### Windows icon နှင့် version info (မဖြစ်မနေ မလိုပါ)

File icon၊ **Details** tab ထဲက အချက်အလက်များနှင့် manifest တို့ကို `winres/winres.json` တွင် သတ်မှတ်ထားပါသည်။ Windows build ကို local တွင်လုပ်ပြီး ၎င်းတို့ပါစေလိုပါက [go-winres](https://github.com/tc-hib/go-winres) ဖြင့် resource ဖိုင်ကို အရင်ထုတ်ပါ။

```powershell
go install github.com/tc-hib/go-winres@latest
cd cmd/tg-dlp-gui
go-winres make --in ../../winres/winres.json --arch amd64
cd ../..
```

ထုတ်လိုက်သည့် `*.syso` ဖိုင်များကို commit မလုပ်ပါ။ GitHub Actions workflow က build တိုင်းအတွက် ဖန်တီးပေးပါသည်။

---

## အသုံးပြုပုံ

1. **tg-dlp GUI** ကို ဖွင့်ပါ။
2. **Settings** (ဂီယာအိုင်ကွန်) သို့မဟုတ် **Manage Accounts** ကိုဖွင့်ပြီး sign in ဝင်ပါ (QR login ပါ ပါသည်)၊ ပြီးလျှင် active account မှန်ကန်ကြောင်း စစ်ပါ။
3. **Download (`dl`)** သို့မဟုတ် **Info (`info`)** ကဲ့သို့ command ကိုရွေးပြီး Telegram URL ကို paste လုပ်ကာ လိုအပ်သည့် flag နှင့် output folder ကို သတ်မှတ်ပါ။
4. လိုအပ်ပါက **After task actions** ကို ရွေးပါ (ဥပမာ **Exit App** သို့မဟုတ် **Shutdown**)။
5. **Start** ကိုနှိပ်ပြီး main window တွင် progress နှင့် log ကို ကြည့်ပါ။ ပြီးခဲ့သော task များကို **History** တွင် ကြည့်နိုင်ပါသည်။

---

## ဒေတာ သိမ်းဆည်းသည့်နေရာ

| OS | Folder |
|---|---|
| Windows | `%AppData%\tg-dlp-gui\` |
| macOS | `~/Library/Application Support/tg-dlp-gui/` |
| Linux | `~/.config/tg-dlp-gui/` |

၎င်းထဲတွင် `config.json` (နောက်ဆုံးသုံးခဲ့သော တန်ဖိုးများ၊ theme၊ window အရွယ်အစား၊ after-task ရွေးချယ်မှု)၊ `history.json` (task history) နှင့် `logs/` (task တစ်ခုလျှင် text log တစ်ဖိုင်) တို့ ပါဝင်ပါသည်။ **About → Data folder** ဖြင့် ဖွင့်နိုင်ပါသည်။

---

## Project ဖွဲ့စည်းပုံ

```text
tg-dlp-gui/
├── .github/workflows/build.yml   # CI: Windows၊ Linux၊ macOS build များ
├── assets/                       # app icon၊ embed လုပ်ထားသော resource များ၊ screenshot များ
├── cmd/tg-dlp-gui/               # program စတင်သည့်နေရာ (main.go)
├── internal/
│   ├── platform/                 # terminal/PTY၊ taskbar progress၊ shutdown/reboot/sleep
│   ├── persist/                  # config၊ task history၊ task တစ်ခုချင်း log
│   ├── progress/                 # tg-dlp output parser၊ size/speed format
│   ├── tgdlp/                    # tg-dlp CLI နှင့် ဆက်သွယ်ခြင်း (ရှာဖွေ၊ account၊ whoami)
│   ├── tgauth/                   # QR login နှင့် session password
│   ├── tgcore/                   # CLI နှင့် မျှသုံးသော tg-dlp package များ၏ မိတ္တူ
│   └── ui/                       # Fyne window နှင့် dialog များ
├── winres/                       # Windows icon၊ version info နှင့် manifest (go-winres)
├── go.mod
├── go.sum
├── LICENSE
└── README.md
```

`dist/` နှင့် ထုတ်ပေးလိုက်သည့် `rsrc_windows_*.syso` ဖိုင်များသည် build output ဖြစ်သဖြင့် git က ignore လုပ်ထားပါသည်။

---

## Development

```bash
go vet ./...
go test ./...
```

`internal/tgcore` သည် session၊ password cache နှင့် account metadata များကို ဖတ်/ရေးသည့် `tg-dlp` code ၏ မိတ္တူ ဖြစ်ပါသည်။ [`internal/tgcore/README.md`](internal/tgcore/README.md) ကို ကြည့်ပါ။ `tg-dlp` က ဤအရာများကို သိမ်းပုံ ပြောင်းလိုက်ပါက GUI နှင့် CLI တို့ ဆက်လက်ကိုက်ညီစေရန် ပြောင်းလဲသွားသည့်ဖိုင်များကို ပြန်ကူးထည့်ပါ။

---

## 💖 Developer ကို ပံ့ပိုးရန်

ဤ app ကို အသုံးဝင်သည်ဟု ယူဆပါက ဆက်လက်ဖန်တီးနိုင်ရန် ပံ့ပိုးပေးနိုင်ပါသည်။

* ⭐ ဤ repository ကို Star ပေးပါ
* 🐛 Bug တင်ပြရန် သို့မဟုတ် feature အကြံပြုရန် [Issues](https://github.com/YawStar/tg-dlp-gui/issues)
* ❤️ [Donate](https://yawstardancebox.github.io/donate/)
* 🌍 ဘာသာပြန်ရာတွင် ကူညီပါ

---

## ကျေးဇူးတင်လွှာ

- [tg-dlp](https://github.com/YawStar/tg-dlp) - ဤ GUI ၏ အခြေခံ command line tool
- [Fyne](https://fyne.io/) - cross-platform GUI toolkit
- [gotd/td](https://github.com/gotd/td) - Telegram client library

---

## လိုင်စင်

ဤ project သည် **MIT License** အောက်တွင် ဖြန့်ချိထားပါသည်။ အသေးစိတ်ကို [LICENSE](LICENSE) ဖိုင်တွင် ကြည့်ပါ။

---

<div align="center">

**[⬆ အပေါ်သို့ ပြန်သွားရန်](#top)**

Made with 💚 by YawHackka

</div>


## Security: Password & Sensitive Data Storage

- Session-password cache is stored in the operating system credential vault, not in a Base64 file.
- The temporary password used by the GUI QR-login flow is passed in memory; the GUI no longer writes it to a `.newpass` file.
- Existing Base64 `.cache` files are migrated to the OS vault on first use. If the vault is unavailable, the old cache file is removed and the application asks for the session password again.
- Proxy URLs containing `username:password@` are stored in the OS vault. `config.json` stores only the proxy address without user information.
- Custom arguments, history targets, command lines, and new task-log lines are redacted for common password/token patterns before they are written to disk.
- Application data and log directories are created with owner-only permissions on Unix-like systems. Windows relies on the current user's AppData ACL.
- On Windows, the keyring backend uses Credential Manager; on macOS it uses Keychain; on Linux it requires a working Secret Service provider (commonly GNOME Keyring). If no OS vault is available, secrets are not written to plaintext files and password remembering is disabled.



### Security limitations to review separately

- `internal/tgauth/qrlogin.go` still decrypts the CLI-compatible `config.enc` using the fixed password `tg-dlp`. This is compatibility/obfuscation, not strong protection for the Telegram API hash. Replacing it requires a coordinated format change in the companion `tg-dlp` CLI; this GUI-only patch intentionally does not break that format.
- The existing minimum session-password length remains 4 characters to avoid invalidating existing sessions. A future coordinated change should raise the minimum for newly created passwords.
- Existing task-log files are not rewritten in bulk. New log lines are redacted, and history/config records are sanitized on load/save, but old log files should be reviewed or deleted if they may contain credentials.
- OS credential vaults protect secrets at rest, but they do not protect against malware or other processes already running as the same logged-in user.

## Task Queue

The main window supports a sequential task queue. Configure a command as usual and choose **Add to Queue** to save its arguments, then add more Download / Upload / Export / other supported tasks. Choose **Start Queue** to execute them one at a time. **Pause Queue** pauses after the current task finishes; **Resume Queue** continues. A selected pending task can be removed, or the queue can be cleared.

When a task fails or is cancelled, the queue asks whether to **Continue Queue** or **Stop Queue**. Continuing processes the remaining tasks, but because the queue had a failure, the configured After Action is skipped. Stopping keeps tasks that have not yet been attempted so they can be started later. After Action runs once only when every task in the queue succeeds. Delete and Purge are excluded from queueing because they require individual destructive-action confirmation. The queue is currently kept in memory for the current app session; it is not persisted after the app closes.
