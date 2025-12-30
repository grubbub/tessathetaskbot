package tasks

import "time"

type Task struct {
	ID        int        `json:"id"`
	Title     string     `json:"title"`
	Status    string     `json:"status"` // pending | current | done
	CreatedAt time.Time  `json:"created_at"`
	DoneAt    *time.Time `json:"done_at,omitempty"`
}
