package infra

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"
)

// 非公開の構造体型をキーにすることで、他パッケージとの衝突を避ける
type txKeyType struct{}

var txKey = txKeyType{}

// withTx は tx を ctx に埋め込む。DoInTx が呼び出す。
func withTx(ctx context.Context, tx *sqlx.Tx) context.Context {
	return context.WithValue(ctx, txKey, tx)
}

// getTx は ctx から tx を取り出す。リポジトリの getDB が呼び出す。
func getTx(ctx context.Context) (*sqlx.Tx, bool) {
	tx, ok := ctx.Value(txKey).(*sqlx.Tx)
	return tx, ok
}

type TxManager struct{ db *sqlx.DB }

func NewTxManager(db *sqlx.DB) *TxManager {
	return &TxManager{db: db}
}

// DoInTx はトランザクションを開始して fn を実行する。
// fn に渡す ctx に tx が埋め込まれるため、リポジトリはトランザクション内で動作する。
// fn がエラーを返せば Rollback、成功すれば Commit する。
func (tm *TxManager) DoInTx(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := tm.db.BeginTxx(ctx, &sql.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	if err := fn(withTx(ctx, tx)); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("rollback: %v, original: %w", rbErr, err)
		}
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}
