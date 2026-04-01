package domain

import "context"

type TaskRepository interface {
	List(ctx context.Context) ([]*Task, error)
	Get(ctx context.Context, id int64) (*Task, error)
	Create(ctx context.Context, title string) (*Task, error)
	UpdateStatus(ctx context.Context, id int64, status TaskStatus) error
}

type CompletionLogRepository interface {
	Create(ctx context.Context, log *CompletionLog) error
}
