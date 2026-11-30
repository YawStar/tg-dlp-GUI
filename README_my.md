# tg-dlp GUI – Performance Optimization

ဒီ ZIP ထဲမှာ Performance အတွက် ပြင်ထားတဲ့ Source File ၆ ခုသာ ပါဝင်ပါတယ်။

## ပြင်ထားတဲ့ Files

| File | ပြင်ဆင်ချက် |
|---|---|
| `internal/progress/scan.go` | CR/LF ကို byte search နဲ့ scan လုပ်ပြီး CRLF ကို delimiter တစ်ခုတည်းအဖြစ် ကိုင်တွယ်ထားသည်။ Buffer အဆုံးမှာ CR ကျန်နေရင် နောက်ထပ် byte ရောက်လာသည်အထိ စောင့်သည်။ |
| `internal/progress/progress.go` | `ParseCleanLine()` ထည့်ထားသည်။ ANSI ဖယ်ရှားပြီးသား line ကို ထပ်မံ Regex ဖြင့် sanitize မလုပ်တော့ပါ။ `ParseLine()` API ကို မူလအတိုင်း ဆက်ထိန်းထားသည်။ |
| `internal/progress/format.go` | `ParseRateBytes()` ထဲက call တိုင်း map တည်ဆောက်မှုကို switch ဖြင့် အစားထိုးထားသည်။ |
| `internal/ui/run.go` | Progress line တစ်ခုချင်းစီအတွက် Fyne UI callback များ အကန့်အသတ်မရှိ Queue ထဲ စုပုံမနေစေရန် UI update callback တစ်ခုသာ pending ဖြစ်ခွင့်ပေးထားသည်။ မူလ refresh interval 150ms ကို မပြောင်းထားပါ။ Duplicate ANSI stripping ကိုလည်း ဖယ်ထားသည်။ Config snapshot ကို UI thread မှာသာ ယူပြီး JSON encoding / disk save ကို background worker သို့ ရွှေ့ထားသည်။ |
| `internal/persist/history.go` | History list Mutex ကို Disk I/O လုပ်နေစဉ် မကိုင်ထားတော့ပါ။ Snapshot ကို copy လုပ်ပြီး serialized persistence ဖြင့် write order ကို ထိန်းထားသည်။ Log file deletion ကိုလည်း Mutex အပြင်သို့ ရွှေ့ထားသည်။ |
| `internal/persist/tasklog.go` | History log tail ဖတ်ရာတွင် ဖိုင်အရွယ်အစားထက် မပိုသော buffer ကိုသာ allocate လုပ်သည်။ Tail စတင်ရာက line boundary ဖြစ်ပြီးသားဆိုရင် ပထမ complete line ကို မဖြတ်ပစ်တော့ပါ။ |

## ထည့်သွင်းနည်း

Project root ထဲသို့ ZIP ကို Extract လုပ်ပြီး အထက်ပါ relative path အတိုင်း File ၆ ခုကို အစားထိုးပါ။

ဒီ ZIP ဟာ အရင် Notification / PTY / Concurrency ပြင်ဆင်မှုတွေ ပါဝင်ပြီးသား `run.go` ကို အခြေခံထားပါတယ်။ အရင်အဆင့်က ပြင်ဆင်မှုတွေကို ဆက်သုံးနေတဲ့ Project မှာသာ အစားထိုးပါ။

## မပြောင်းထားတဲ့အရာများ

- Download / Upload command logic
- PTY lifecycle နဲ့ process cleanup
- Task cancellation behavior
- Progress UI refresh interval (150ms)
- UI layout / widgets
- Telegram authentication
- Existing command-line arguments

## Testing

- `internal/progress`: isolated `go test -race` passed.
- `internal/persist`: isolated concurrent history persistence and log-tail tests with `go test -race` passed.
- Full Fyne application build/runtime ကိုတော့ Go 1.27.2 လိုအပ်ချက်ကြောင့် ဒီ environment မှာ မစမ်းသပ်နိုင်ခဲ့ပါ။
