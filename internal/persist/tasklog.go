package persist

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type TaskLogger struct {
	mu        sync.Mutex
	f         *os.File
	w         *bufio.Writer
	n         int64
	truncated bool
	lastFlush time.Time
}

// Line appends one line (nil-safe). Output stops at maxTaskLogBytes.
func (t *TaskLogger) Line(s string) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.f == nil || t.truncated {
		return
	}
	if t.n > maxTaskLogBytes {
		t.truncated = true
		_, _ = t.w.WriteString("[log truncated: size limit reached]\n")
		_ = t.w.Flush()
		return
	}
	line := time.Now().Format("15:04:05") + "  " + RedactSensitiveText(s) + "\n"
	n, _ := t.w.WriteString(line)
	t.n += int64(n)
	if time.Since(t.lastFlush) > time.Second {
		_ = t.w.Flush()
		t.lastFlush = time.Now()
	}
}

func (t *TaskLogger) Close() {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.f == nil {
		return
	}
	_ = t.w.Flush()
	_ = t.f.Close()
	t.f = nil
}

// TaskLog is the log of the task that is running right now (nil if none).
var TaskLog atomic.Pointer[TaskLogger]

func NewTaskLogger(path string) *TaskLogger {
	f, err := os.Create(path)
	if err != nil {
		return nil
	}
	return &TaskLogger{f: f, w: bufio.NewWriterSize(f, 64*1024), lastFlush: time.Now()}
}

// ReadLogTail returns at most maxBytes from the end of a task log.
func ReadLogTail(name string, maxBytes int64) (string, error) {
	f, err := os.Open(filepath.Join(LogsDir(), name))
	if err != nil {
		return "", err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return "", err
	}
	if maxBytes <= 0 || st.Size() == 0 {
		return "", nil
	}
	prefix := ""
	dropPartialLine := false
	if st.Size() > maxBytes {
		start := st.Size() - maxBytes
		if start > 0 {
			var previous [1]byte
			if _, err := f.ReadAt(previous[:], start-1); err != nil {
				return "", err
			}
			dropPartialLine = previous[0] != '\n'
		}
		if _, err := f.Seek(start, 0); err != nil {
			return "", err
		}
		if maxBytes < 1024 {
			prefix = fmt.Sprintf("... (showing the last %d bytes, open the log file to see everything)\n", maxBytes)
		} else {
			prefix = fmt.Sprintf("... (showing the last %d KiB, open the log file to see everything)\n", maxBytes/1024)
		}
	}
	readSize := maxBytes
	if st.Size() < readSize {
		readSize = st.Size()
	}
	b := make([]byte, int(readSize))
	n, _ := f.Read(b)
	s := string(b[:n])
	if dropPartialLine {
		if i := strings.IndexByte(s, '\n'); i >= 0 {
			s = s[i+1:] // drop only a genuinely partial first line
		} else {
			s = ""
		}
	}
	return prefix + s, nil
}

// RedactArgs masks secrets before a command line is written to history:
// passwords inside URLs (http://user:pass@host) and the value after --password.
func RedactArgs(args []string) []string {
	out := make([]string, len(args))
	maskNext := false
	for i, a := range args {
		switch {
		case i == 1 && args[0] == "config-pw": // config-pw <password> [--profile name]
			out[i] = "***"
		case maskNext:
			out[i] = "***"
			maskNext = false
		case isSensitiveFlag(a):
			out[i] = a
			maskNext = true
		case strings.Contains(a, "://"):
			out[i] = RedactURLPassword(a)
		default:
			out[i] = a
		}
	}
	return out
}

var urlPasswordRe = regexp.MustCompile(`(://[^/:@\s]+:)[^@/\s]+@`)
var sensitiveValueRe = regexp.MustCompile(`(?i)(--(?:password|pass|token|access-token|api-hash|api_hash|secret|auth-token)(?:=|\s+))("[^"]*"|'[^']*'|[^\s]+)`)
var querySecretRe = regexp.MustCompile(`(?i)([?&](?:password|token|access_token|api_hash|secret|key)=)[^&#\s]+`)
var configPasswordRe = regexp.MustCompile(`(?i)(\bconfig-(?:pw|session-password)\s+)([^\s]+)`)

func isSensitiveFlag(s string) bool {
	switch strings.ToLower(s) {
	case "--password", "--pass", "--token", "--access-token", "--api-hash", "--api_hash", "--secret", "--auth-token":
		return true
	}
	return false
}

func RedactURLPassword(s string) string {
	return urlPasswordRe.ReplaceAllString(s, "${1}***@")
}

// RedactSensitiveText removes common credential forms from strings that are
// persisted in config, history, or task logs. It does not modify live arguments.
func RedactSensitiveText(s string) string {
	s = RedactURLPassword(s)
	s = sensitiveValueRe.ReplaceAllString(s, "${1}***")
	s = querySecretRe.ReplaceAllString(s, "${1}***")
	s = configPasswordRe.ReplaceAllString(s, "${1}***")
	return s
}

// CmdShortName: "Download (dl)" -> "dl"
func CmdShortName(title string) string {
	if i := strings.LastIndex(title, "("); i >= 0 {
		if j := strings.Index(title[i:], ")"); j > 0 {
			return title[i+1 : i+j]
		}
	}
	return "task"
}
