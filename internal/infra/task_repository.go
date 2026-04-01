package infra

import (
	"context"
	"fmt"
	"sample-tx-usecase-layer/internal/domain"
	"time"

	"github.com/jmoiron/sqlx"
)

type taskRepository struct {
	db *sqlx.DB
}

func NewTaskRepository(db *sqlx.DB) domain.TaskRepository {
	return &taskRepository{db: db}
}

// getDB は ctx に tx があればそれを、なければ db を返す。
// リポジトリの全メソッドがこれを経由することで、
// トランザクションの有無によらず同じ実装が使い回せる。
func (r *taskRepository) getDB(ctx context.Context) sqlx.ExtContext {
	if tx, ok := getTx(ctx); ok {
		return tx
	}
	return r.db
}

func (r *taskRepository) List(ctx context.Context) ([]*domain.Task, error) {
	var tasks []*domain.Task
	err := sqlx.SelectContext(ctx, r.getDB(ctx), &tasks,
		`SELECT id, title, status, created_at, updated_at
		 FROM tasks
		 ORDER BY created_at DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	return tasks, nil
}

func (r *taskRepository) Get(ctx context.Context, id int64) (*domain.Task, error) {
	var task domain.Task
	err := sqlx.GetContext(ctx, r.getDB(ctx), &task,
		`SELECT id, title, status, created_at, updated_at
		 FROM tasks
		 WHERE id = $1`,
		id,
	)
	if err != nil {
		return nil, fmt.Errorf("get task id=%d: %w", id, err)
	}
	return &task, nil
}

func (r *taskRepository) Create(ctx context.Context, title string) (*domain.Task, error) {
	var task domain.Task
	now := time.Now()
	err := sqlx.GetContext(ctx, r.getDB(ctx), &task,
		`INSERT INTO tasks (title, status, created_at, updated_at)
		 VALUES ($1, $2, $3, $3)
		 RETURNING id, title, status, created_at, updated_at`,
		title, domain.TaskStatusPending, now,
	)
	if err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}
	return &task, nil
}

func (r *taskRepository) UpdateStatus(ctx context.Context, id int64, status domain.TaskStatus) error {
	_, err := r.getDB(ctx).ExecContext(ctx,
		`UPDATE tasks SET status = $1, updated_at = $2 WHERE id = $3`,
		status, time.Now(), id,
	)
	if err != nil {
		return fmt.Errorf("update task status id=%d: %w", id, err)
	}
	return nil
}
