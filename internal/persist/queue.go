package persist

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// QueueTask is the durable representation of a queued command. Runtime-only
// progress and process state are intentionally excluded so restored tasks
// always return as waiting and must be started explicitly by the user.
type QueueTask struct {
	ID     string      `json:"id,omitempty"`
	Title  string      `json:"title"`
	Args   []string    `json:"args"`
	Target string      `json:"target,omitempty"`
	Form   FormProfile `json:"form,omitempty"`
}

func queuePath() string { return filepath.Join(AppDataDir(), "queue.json") }

// LoadQueue reads the last saved pending queue. Missing or invalid files are
// treated as an empty queue; the damaged file is left untouched for recovery.
func LoadQueue() ([]QueueTask, error) {
	b, err := os.ReadFile(queuePath())
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var tasks []QueueTask
	if err := json.Unmarshal(b, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

// SaveQueue atomically stores the pending tasks. The containing app-data
// directory and file are restricted to the current user (0600/0700).
func SaveQueue(tasks []QueueTask) error {
	if len(tasks) == 0 {
		if err := os.Remove(queuePath()); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	b, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	path := queuePath()
	if old, err := os.ReadFile(path); err == nil && string(old) == string(b) {
		return nil
	}
	return writeFileAtomic(path, b)
}
