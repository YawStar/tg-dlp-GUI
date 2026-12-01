package persist

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

type HistoryEntry struct {
	ID        string       `json:"id"`
	Command   string       `json:"command"` // e.g. "Download (dl)"
	Target    string       `json:"target"`  // URL / path / channel typed in the first field
	CmdLine   string       `json:"cmdline"` // passwords masked
	Started   time.Time    `json:"started"`
	Ended     time.Time    `json:"ended,omitempty"`
	Status    string       `json:"status"` // running | finished | failed | cancelled | interrupted
	ExitCode  int          `json:"exit_code"`
	Summary   string       `json:"summary,omitempty"` // e.g. "68 / 210744 files"
	LogFile   string       `json:"log_file,omitempty"`
	OutputDir string       `json:"output_dir,omitempty"` // absolute output directory for download/export tasks
	Form      *FormProfile `json:"form,omitempty"`       // lets the user load the settings back
}

type HistoryStore struct {
	mu        sync.Mutex
	persistMu sync.Mutex // serializes disk snapshots without holding mu during file I/O
	path      string
	entries   []HistoryEntry // oldest first
	onChange  func()         // optional, called after every change (any goroutine)
}

func (h *HistoryStore) persistLocked() {
	b, err := json.MarshalIndent(h.entries, "", "  ")
	if err != nil {
		return
	}
	_ = writeFileAtomic(h.path, b)
}

// persist snapshots the current entries under mu, then performs JSON encoding
// and disk I/O without blocking readers of the in-memory history list.
// persistMu ensures concurrent snapshots are written in a consistent order.
func (h *HistoryStore) persist() {
	h.persistMu.Lock()
	defer h.persistMu.Unlock()

	h.mu.Lock()
	entries := make([]HistoryEntry, len(h.entries))
	copy(entries, h.entries)
	for i := range entries {
		if entries[i].Form != nil {
			form := *entries[i].Form
			if form.Checks != nil {
				checks := make(map[string]bool, len(form.Checks))
				for key, value := range form.Checks {
					checks[key] = value
				}
				form.Checks = checks
			}
			entries[i].Form = &form
		}
	}
	path := h.path
	h.mu.Unlock()

	b, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return
	}
	_ = writeFileAtomic(path, b)
}

func (h *HistoryStore) notify() {
	h.mu.Lock()
	cb := h.onChange
	h.mu.Unlock()
	if cb != nil {
		cb()
	}
}

func (h *HistoryStore) SetOnChange(cb func()) {
	h.mu.Lock()
	h.onChange = cb
	h.mu.Unlock()
}

func sanitizeHistoryEntry(e HistoryEntry) HistoryEntry {
	e.Target = RedactSensitiveText(e.Target)
	e.CmdLine = RedactSensitiveText(e.CmdLine)
	if e.Form != nil {
		form := *e.Form
		if form.Checks != nil {
			checks := make(map[string]bool, len(form.Checks))
			for key, value := range form.Checks {
				checks[key] = value
			}
			form.Checks = checks
		}
		form.Primary = RedactSensitiveText(form.Primary)
		form.Secondary = RedactSensitiveText(form.Secondary)
		form.Tertiary = RedactSensitiveText(form.Tertiary)
		form.Quaternary = RedactSensitiveText(form.Quaternary)
		form.Template = RedactSensitiveText(form.Template)
		form.Extra = RedactSensitiveText(form.Extra)
		e.Form = &form
	}
	return e
}

func (h *HistoryStore) Add(e HistoryEntry) {
	e = sanitizeHistoryEntry(e)
	var remove []string
	h.mu.Lock()
	h.entries = append(h.entries, e)
	for len(h.entries) > maxHistoryEntries {
		if old := h.entries[0]; old.LogFile != "" {
			remove = append(remove, filepath.Join(LogsDir(), old.LogFile))
		}
		h.entries = h.entries[1:]
	}
	h.mu.Unlock()
	for _, path := range remove {
		_ = os.Remove(path)
	}
	h.persist()
	h.notify()
}

func (h *HistoryStore) Update(e HistoryEntry) {
	e = sanitizeHistoryEntry(e)
	h.mu.Lock()
	for i := range h.entries {
		if h.entries[i].ID == e.ID {
			h.entries[i] = e
			break
		}
	}
	h.mu.Unlock()
	h.persist()
	h.notify()
}

func (h *HistoryStore) Delete(id string) {
	logPath := ""
	h.mu.Lock()
	for i := range h.entries {
		if h.entries[i].ID == id {
			if lf := h.entries[i].LogFile; lf != "" {
				logPath = filepath.Join(LogsDir(), lf)
			}
			h.entries = append(h.entries[:i], h.entries[i+1:]...)
			break
		}
	}
	h.mu.Unlock()
	if logPath != "" {
		_ = os.Remove(logPath)
	}
	h.persist()
	h.notify()
}

func (h *HistoryStore) Clear() {
	var remove []string
	h.mu.Lock()
	for _, e := range h.entries {
		if e.LogFile != "" {
			remove = append(remove, filepath.Join(LogsDir(), e.LogFile))
		}
	}
	h.entries = nil
	h.mu.Unlock()
	for _, path := range remove {
		_ = os.Remove(path)
	}
	h.persist()
	h.notify()
}

// List returns a copy, newest first.
func (h *HistoryStore) List() []HistoryEntry {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]HistoryEntry, len(h.entries))
	for i, e := range h.entries {
		out[len(h.entries)-1-i] = e
	}
	return out
}

func OpenHistory() *HistoryStore {
	h := &HistoryStore{path: filepath.Join(AppDataDir(), "history.json")}
	if b, err := os.ReadFile(h.path); err == nil {
		_ = json.Unmarshal(b, &h.entries)
	}
	// Sanitize older history entries that may predate credential redaction.
	for i := range h.entries {
		h.entries[i] = sanitizeHistoryEntry(h.entries[i])
	}
	// anything still "running" at startup belongs to a previous run that died
	dirty := false
	for i := range h.entries {
		if h.entries[i].Status == "running" {
			h.entries[i].Status = "interrupted"
			dirty = true
		}
	}
	if dirty || len(h.entries) > 0 {
		h.persistLocked()
	}
	return h
}

// HistSummary holds the last "N / M files" (or size) text of the running task.
var HistSummary atomic.Value // string
