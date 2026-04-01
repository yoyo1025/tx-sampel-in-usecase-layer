package domain

import "time"

type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"
	TaskStatusCompleted TaskStatus = "completed"
)

type Task struct {
	ID        int64      `db:"id"         json:"id"`
	Title     string     `db:"title"      json:"title"`
	Status    TaskStatus `db:"status"     json:"status"`
	CreatedAt time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt time.Time  `db:"updated_at" json:"updated_at"`
}

type CompletionLog struct {
	ID          int64     `db:"id"`
	TaskID      int64     `db:"task_id"`
	CompletedAt time.Time `db:"completed_at"`
	Memo        string    `db:"memo"`
}
