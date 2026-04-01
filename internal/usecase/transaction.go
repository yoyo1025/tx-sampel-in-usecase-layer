package usecase

import "context"

type TxManager interface {
	DoInTx(ctx context.Context, fn func(ctx context.Context) error) error
}
