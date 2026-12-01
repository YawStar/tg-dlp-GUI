// Package queue contains the task model shared by the queue manager and UI.
package queue

import "time"

type TaskStatus string

const (
	StatusWaiting     TaskStatus = "waiting"
	StatusRunning     TaskStatus = "running"
	StatusCompleted   TaskStatus = "completed"
	StatusFailed      TaskStatus = "failed"
	StatusCancelled   TaskStatus = "cancelled"
	StatusInterrupted TaskStatus = "interrupted"
)

// Task describes one queued operation. Runtime-only fields are intentionally
// kept in the model now so later queue persistence can use the same structure.
type Task struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Args      []string   `json:"args"`
	Status    TaskStatus `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	StartedAt time.Time  `json:"started_at,omitempty"`
	EndedAt   time.Time  `json:"ended_at,omitempty"`
	LastError string     `json:"last_error,omitempty"`
}
