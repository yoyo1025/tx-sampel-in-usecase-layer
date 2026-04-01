package usecase

import (
	"context"
	"fmt"
	"sample-tx-usecase-layer/internal/domain"
	"time"
)

type TaskUsecase struct {
	taskRepo domain.TaskRepository
	logRepo  domain.CompletionLogRepository
	txm      TxManager
}

func NewTaskUsecase(
	taskRepo domain.TaskRepository,
	logRepo domain.CompletionLogRepository,
	txm TxManager,
) *TaskUsecase {
	return &TaskUsecase{
		taskRepo: taskRepo,
		logRepo:  logRepo,
		txm:      txm,
	}
}

func (u *TaskUsecase) ListTasks(ctx context.Context) ([]*domain.Task, error) {
	return u.taskRepo.List(ctx)
}

func (u *TaskUsecase) GetTask(ctx context.Context, id int64) (*domain.Task, error) {
	return u.taskRepo.Get(ctx, id)
}

func (u *TaskUsecase) CreateTask(ctx context.Context, title string) (*domain.Task, error) {
	return u.taskRepo.Create(ctx, title)
}

// CompleteTask は複数の書き込みをひとつのトランザクションにまとめるユースケース。
// (2) が失敗した場合、(1) もロールバックされる。
func (u *TaskUsecase) CompleteTask(ctx context.Context, id int64, memo string) (*domain.Task, error) {
	var updated *domain.Task

	if err := u.txm.DoInTx(ctx, func(ctx context.Context) error {
		// (1) tasks のステータスを「完了」に UPDATE
		if err := u.taskRepo.UpdateStatus(ctx, id, domain.TaskStatusCompleted); err != nil {
			return fmt.Errorf("update status: %w", err)
		}

		// (2) completion_logs に完了ログを INSERT
		if err := u.logRepo.Create(ctx, &domain.CompletionLog{
			TaskID:      id,
			CompletedAt: time.Now(),
			Memo:        memo,
		}); err != nil {
			return fmt.Errorf("create completion log: %w", err)
		}

		// (3) 更新後のタスクを SELECT して返す
		task, err := u.taskRepo.Get(ctx, id)
		if err != nil {
			return fmt.Errorf("get updated task: %w", err)
		}
		updated = task
		return nil
	}); err != nil {
		return nil, err
	}

	return updated, nil
}
