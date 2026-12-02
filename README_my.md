<div align="center">
  <img src="assets/app-icon.png" alt="tg-dlp GUI Icon" width="128" height="128" />
  <h1>tg-dlp GUI</h1>
  <p><strong>tg-dlp</strong> အတွက် <strong>Go</strong> နှင့် <strong>Fyne</strong> ဖြင့် ရေးသားထားသော Windows၊ macOS၊ Linux သုံးမျိုးလုံးတွင် အသုံးပြုနိုင်သည့် ဂရပ်ဖစ် (GUI) အပလီကေးရှင်း။</p>
  <p>CLI flag များကို အလွတ်မမှတ်ဘဲ Telegram မီဒီယာများကို download၊ upload၊ export၊ backup၊ restore လုပ်နိုင်ပြီး account နှင့် session များကို စီမံကာ task တိုင်းကို window တစ်ခုတည်းမှ ကြည့်ရှုနိုင်ပါသည်။</p>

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

### Download ပြင်ဆင်ခြင်းနှင့် လုပ်ဆောင်ခြင်း
<p align="center">
  <img src="assets/screenshots/Prepaire_Download.png" alt="Prepare Download" width="49%">
  <img src="assets/screenshots/Download.png" alt="Download Progress" width="49%">
</p>

### Info ထုတ်ယူခြင်း
<p align="center"><img src="assets/screenshots/Fetch_Info.png" alt="Fetch Info" width="720"></p>

### Account စီမံခြင်းနှင့် Settings
<p align="center">
  <img src="assets/screenshots/Manage_Accounts.png" alt="Manage Accounts" width="49%">
  <img src="assets/screenshots/Settings.png" alt="Settings" width="49%">
</p>

### About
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

- **tg-dlp** (command line tool)။ GUI သည် အောက်ပါအစီအစဉ်အတိုင်း ရှာပါသည်။
  1. စနစ်၏ `PATH`
  2. GUI exe ရှိသည့် folder
  3. လက်ရှိ working directory

  မတွေ့ပါက **"tg-dlp not found"** dialog ပေါ်လာပြီး download လင့်ခ်ကို ပြပါသည် (Windows တွင် copy ကူးနိုင်သည့် install command ပါ ပါသည်)။
  [tg-dlp releases](https://github.com/YawStar/tg-dlp/releases/latest) တွင် ရယူနိုင်ပါသည်။
- Windows 10 နှင့်အထက်၊ macOS 10.15 နှင့်အထက်၊ သို့မဟုတ် X11 / Wayland ပါသော Linux desktop။

---

## Download လုပ်ရန်

ထောက်ပံ့ထားသော platform အားလုံးအတွက် အဆင်သင့်တည်ဆောက်ထားသော binary များကို [**Releases**](https://github.com/YawStar/tg-dlp-gui/releases/latest) စာမျက်နှာမှ တိုက်ရိုက် ဒေါင်းလုဒ်ဆွဲနိုင်ပါသည်။ Source မှ build လုပ်ရန် မလိုအပ်ပါ။

နောက်ဆုံး release သို့သွားပြီး သင့်စနစ်နှင့် ကိုက်ညီသော ဖိုင်ကို ဒေါင်းလုဒ်ဆွဲပါ။

| Platform | Release ဖိုင် / Format | အသေးစိတ် |
| :--- | :--- | :--- |
| **Windows (64-bit)** | `tg-dlp-GUI_v1.0.1_9_Windows_x64_Setup.exe`<br>`tg-dlp-GUI_v1.0.1_9_Windows_x64_Portable.zip` | Installer သို့မဟုတ် Portable ဗားရှင်း။ |
| **Windows (32-bit)** | `tg-dlp-GUI_v1.0.1_9_Windows_x32_Setup.exe`<br>`tg-dlp-GUI_v1.0.1_9_Windows_x32_Portable.zip` | Installer သို့မဟုတ် Portable ဗားရှင်း။ |
| **Linux (64-bit)** | `tg-dlp-gui_v1.0.1_9_amd64.deb`<br>`tg-dlp-GUI_v1.0.1_9_Linux_amd64_AppImage`<br>`tg-dlp-GUI_v1.0.1_9_Linux_amd64_Portable.zip` | Debian/Ubuntu အတွက် `.deb`၊ စကြဝဠာ Linux အတွက် `.AppImage` သို့မဟုတ် Portable zip ကို ရွေးပါ။ |
| **Linux (32-bit)** | `tg-dlp-gui_v1.0.1_9_i386.deb`<br>`tg-dlp-GUI_v1.0.1_9_Linux_i386_AppImage`<br>`tg-dlp-GUI_v1.0.1_9_Linux_i386_Portable.zip` | 32-bit Linux စနစ်ဟောင်းများအတွက်။ |
| **macOS (Intel)** | `tg-dlp-GUI_v1.0.1_9_macOS_Intel.dmg`<br>`tg-dlp-GUI_v1.0.1_9_macOS_Intel_Portable.zip` | DMG installer သို့မဟုတ် Portable zip။ |
| **macOS (Apple Silicon)** | `tg-dlp-GUI_v1.0.1_9_macOS_Apple_Silicon.dmg`<br>`tg-dlp-GUI_v1.0.1_9_macOS_Apple_Silicon_Portable.zip` | M1/M2/M3 chip များအတွက်။ DMG သို့မဟုတ် Portable zip။ |

> **မှတ်ချက်:** Build များကို code-sign မလုပ်ထားပါ။ Windows SmartScreen က ပထမဆုံးအကြိမ် သတိပေးနိုင်ပါသည် (**More info → Run anyway** ကိုရွေးပါ)။ macOS တွင် app ပေါ်ကို right-click နှိပ်ပြီး **Open** ကိုရွေးရန် လိုနိုင်သည်၊ သို့မဟုတ် `xattr -dr com.apple.quarantine tg-dlp-gui.app` ကို run ပါ။

---

## Source မှ Build လုပ်ရန်

အကယ်၍ သင်ကိုယ်တိုင် application ကို build လုပ်လိုပါက အောက်ပါအဆင့်များကို လိုက်နာပါ။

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

## လုံခြုံရေး (Security)

- Session-password cache ကို OS ၏ credential vault တွင် သိမ်းဆည်းထားပြီး Base64 ဖိုင်အဖြစ် မသိမ်းပါ။
- GUI QR-login လုပ်ငန်းစဉ်တွင် အသုံးပြုသော ယာယီ password ကို memory ထဲတွင်သာ ပို့ဆောင်ပြီး၊ GUI က ၎င်းကို `.newpass` ဖိုင်အဖြစ် မရေးတော့ပါ။
- ရှိပြီးသား Base64 `.cache` ဖိုင်များကို ပထမဆုံးအသုံးပြုချိန်တွင် OS vault သို့ ပြောင်းရွှေ့ပါသည်။ Vault မရရှိနိုင်ပါက cache ဖိုင်ဟောင်းကို ဖျက်ပြီး application က session password ကို ပြန်တောင်းပါသည်။
- `username:password@` ပါသော Proxy URL များကို OS vault တွင် သိမ်းဆည်းပါသည်။ `config.json` တွင် အသုံးပြုသူအချက်အလက်မပါသော proxy လိပ်စာကိုသာ သိမ်းပါသည်။
- Custom arguments၊ history targets၊ command lines နှင့် task-log လိုင်းအသစ်များကို disk သို့ မရေးမီ password/token ပုံစံများအတွက် ဖုံးကွယ် (redact) လုပ်ပါသည်။
- Unix-like စနစ်များတွင် application data နှင့် log directory များကို ပိုင်ရှင်သာ အသုံးပြုနိုင်သော ခွင့်ပြုချက်များဖြင့် ဖန်တီးပါသည်။ Windows တွင် လက်ရှိအသုံးပြုသူ၏ AppData ACL ကို အားထားပါသည်။
- Windows တွင် keyring backend က Credential Manager ကို သုံးပြီး၊ macOS တွင် Keychain ကို သုံးကာ၊ Linux တွင် အလုပ်လုပ်သော Secret Service provider (အများအားဖြင့် GNOME Keyring) လိုအပ်ပါသည်။ OS vault မရရှိနိုင်ပါက secret များကို plaintext ဖိုင်များအဖြစ် မရေးဘဲ password မှတ်သားခြင်းကို ပိတ်ထားပါသည်။

### သီးခြားစစ်ဆေးရန် လုံခြုံရေး ကန့်သတ်ချက်များ

- `internal/tgauth/qrlogin.go` သည် CLI-compatible `config.enc` ကို ပုံသေ password `tg-dlp` ဖြင့် ဆက်လက် decrypt လုပ်ပါသည်။ ၎င်းသည် compatibility/obfuscation ဖြစ်ပြီး Telegram API hash အတွက် ခိုင်မာသော ကာကွယ်မှု မဟုတ်ပါ။ ၎င်းကို အစားထိုးရန် companion `tg-dlp` CLI တွင် ပေါင်းစပ်ထားသော format ပြောင်းလဲမှု လိုအပ်ပါသည်။ ဤ GUI-only patch က ထို format ကို တမင်တကာ မချိုးဖျက်ပါ။
- ရှိပြီးသား session-password အနည်းဆုံး အရှည်မှာ ၄ လုံး ဖြစ်ပြီး ရှိပြီးသား session များကို မပျက်စီးစေရန် ဖြစ်ပါသည်။ အနာဂတ်တွင် ပေါင်းစပ်ထားသော ပြောင်းလဲမှုတစ်ခုက အသစ်ဖန်တီးသော password များအတွက် အနည်းဆုံးအရှည်ကို တိုးသင့်ပါသည်။
- ရှိပြီးသား task-log ဖိုင်များကို အစုလိုက်အပြုံလိုက် ပြန်မရေးပါ။ log လိုင်းအသစ်များကို redact လုပ်ပြီး၊ history/config မှတ်တမ်းများကို load/save တွင် သန့်စင်ပေးပါသည်။ သို့သော် credentials များ ပါဝင်နိုင်သော log ဖိုင်ဟောင်းများကို ပြန်လည်စစ်ဆေးခြင်း သို့မဟုတ် ဖျက်ခြင်း ပြုလုပ်သင့်ပါသည်။
- OS credential vault များက secret များကို rest တွင် ကာကွယ်ပေးသော်လည်း တူညီသော logged-in အသုံးပြုသူအဖြစ် လုပ်ဆောင်နေသော malware သို့မဟုတ် အခြား process များမှ ကာကွယ်ပေးခြင်း မရှိပါ။

---

## Task တန်းစီခြင်း (Task Queue)

Main window သည် အစဉ်လိုက် task တန်းစီခြင်းကို ထောက်ပံ့ပါသည်။ Command တစ်ခုကို ပုံမှန်အတိုင်း ပြင်ဆင်ပြီး ၎င်း၏ argument များကို သိမ်းဆည်းရန် **Add to Queue** ကို ရွေးပါ၊ ထို့နောက် Download / Upload / Export / အခြားထောက်ပံ့သော task များကို ထပ်ထည့်ပါ။ ၎င်းတို့ကို တစ်ခုချင်းစီ အလုပ်လုပ်ရန် **Start Queue** ကို ရွေးပါ။ **Pause Queue** သည် လက်ရှိ task ပြီးဆုံးပြီးနောက် ခေတ္တရပ်ပါသည်။ **Resume Queue** က ဆက်လုပ်ပါသည်။ ရွေးထားသော စောင့်ဆိုင်းနေသည့် task ကို ဖယ်ရှားနိုင်သည် သို့မဟုတ် တန်းစီခြင်းတစ်ခုလုံးကို ရှင်းနိုင်ပါသည်။

Task တစ်ခု မအောင်မြင်ပါက သို့မဟုတ် ဖျက်သိမ်းခံရပါက တန်းစီခြင်းက **Continue Queue** သို့မဟုတ် **Stop Queue** လုပ်မည်ကို မေးပါသည်။ ဆက်လုပ်ခြင်းက ကျန်ရှိသော task များကို လုပ်ဆောင်ပေးသော်လည်း တန်းစီခြင်းတွင် မအောင်မြင်မှုရှိခဲ့သောကြောင့် သတ်မှတ်ထားသော After Action ကို ကျော်သွားပါသည်။ ရပ်ခြင်းက မကြိုးစားရသေးသော task များကို နောက်ပိုင်းတွင် စတင်နိုင်ရန် သိမ်းထားပါသည်။ တန်းစီခြင်းရှိ task အားလုံး အောင်မြင်မှသာ After Action သည် တစ်ကြိမ်သာ အလုပ်လုပ်ပါသည်။ Delete နှင့် Purge တို့သည် တစ်ခုချင်း ပျက်စီးစေသော လုပ်ဆောင်ချက် အတည်ပြုချက် လိုအပ်သောကြောင့် တန်းစီခြင်းမှ ဖယ်ထုတ်ထားပါသည်။ လက်ရှိတွင် တန်းစီခြင်းကို လက်ရှိ app session အတွက် memory တွင်သာ သိမ်းထားပြီး app ပိတ်ပြီးနောက် ဆက်လက်မတည်ရှိပါ။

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
