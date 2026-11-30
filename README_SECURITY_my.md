# tg-dlp-GUI Security Fix

ဒီ patch ကို ယခင် Notification / PTY / Concurrency / Performance patch များ ထည့်ပြီးသား Project ပေါ်တွင် အသုံးပြုရန် ရည်ရွယ်ထားသည်။

## ပြင်ထားသောအချက်များ

1. Session password cache ကို Base64 `.cache` ဖိုင်အစား OS Credential Vault ထဲသို့ သိမ်းသည်။
2. အရင် Base64 cache ရှိနေပါက ပထမဆုံးအသုံးပြုချိန်တွင် OS Vault သို့ တစ်ကြိမ် migrate လုပ်ပြီး plaintext cache ဖိုင်ကို ဖျက်သည်။ Vault မရနိုင်ပါက plaintext fallback မလုပ်ဘဲ password ပြန်မေးမည်။
3. GUI QR login အတွက် password ကို `.newpass` ဖိုင်ထဲမရေးတော့ဘဲ memory ထဲမှ client သို့ပို့သည်။
4. Proxy URL ထဲက username/password ကို OS Vault ထဲသိမ်းပြီး `config.json` ထဲတွင် userinfo မပါစေတော့ပါ။
5. Config / History / Task Log တွင် URL credentials နှင့် အများသုံး password/token flags များကို redact လုပ်သည်။
6. App data နှင့် logs directory များကို Unix-like OS များတွင် owner-only permission ဖြင့် ဖန်တီး/ပြင်ဆင်သည်။
7. Account rename/remove ပြုလုပ်ချိန် OS Vault ထဲက password cache ကိုလည်း လိုက်လံရွှေ့/ဖျက်သည်။
8. Session key derivation အတွက် ယာယီ password/key byte slices များကို အသုံးပြုပြီးနောက် wipe လုပ်သည်။

## OS Credential Vault

- Windows: Credential Manager
- macOS: Keychain
- Linux: Secret Service (ဥပမာ GNOME Keyring) လိုအပ်သည်။

OS Vault မရနိုင်ပါက password ကို plaintext file ထဲသို့ မသိမ်းပါ။ Remember-password feature သည် အလုပ်မလုပ်နိုင်ဘဲ password ကို ပြန်ရိုက်ထည့်ရမည်။

## အစားထိုးရမည့် Files

ZIP ထဲရှိ path အတိုင်း Project Root ထဲသို့ copy/overwrite လုပ်ပါ။ `go.mod` နှင့် `go.sum` ကိုလည်း အစားထိုးပါ။

## Tests

- Persist package tests: passed (in-memory keyring test provider)
- Session package tests: passed (in-memory keyring + local compile stubs for unavailable external modules)
- Accounts package tests: passed (same local test setup)
- Race detector: passed for those three packages under that test setup
- Full GUI build / real OS Credential Vault integration: not tested in this environment

## သိထားရမည့် Limitations

- `config.enc` ကို companion CLI နှင့် format မပြတ်စေရန် fixed password `tg-dlp` ဖြင့် decrypt လုပ်နေဆဲဖြစ်သည်။ ထို့ကြောင့် API hash အတွက် strong at-rest protection မဟုတ်ပါ။ CLI နှင့်အတူ format ပြောင်းရန် သီးခြား coordinated update လိုအပ်သည်။
- Session password အနည်းဆုံး 4 characters သတ်မှတ်ချက်ကို backward compatibility ကြောင့် မပြောင်းထားပါ။
- ယခင်က ရေးပြီးသား task log files များကို အစုလိုက် ပြန်လည် redact မလုပ်ထားပါ။ အသစ်ရေးမည့် log lines များကိုသာ redact လုပ်သည်။
- OS Vault သည် logged-in user တူညီသော malware/process များမှ အပြည့်အဝ မကာကွယ်နိုင်ပါ။
