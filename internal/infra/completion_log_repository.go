package infra

import (
	"context"
	"fmt"
	"sample-tx-usecase-layer/internal/domain"

	"github.com/jmoiron/sqlx"
)

type completionLogRepository struct {
	db *sqlx.DB
}

func NewCompletionLogRepository(db *sqlx.DB) domain.CompletionLogRepository {
	return &completionLogRepository{db: db}
}

func (r *completionLogRepository) getDB(ctx context.Context) sqlx.ExtContext {
	if tx, ok := getTx(ctx); ok {
		return tx
	}
	return r.db
}

func (r *completionLogRepository) Create(ctx context.Context, log *domain.CompletionLog) error {
	_, err := r.getDB(ctx).ExecContext(ctx,
		`INSERT INTO completion_logs (task_id, completed_at, memo)
		 VALUES ($1, $2, $3)`,
		log.TaskID, log.CompletedAt, log.Memo,
	)
	if err != nil {
		return fmt.Errorf("create completion log task_id=%d: %w", log.TaskID, err)
	}
	return nil
}
