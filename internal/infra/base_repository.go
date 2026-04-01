package infra

import (
	"context"

	"github.com/jmoiron/sqlx"
)

type baseRepository struct {
	db *sqlx.DB
}

// getDB は ctx に tx があればそれを、なければ db を返す。
// リポジトリの全メソッドがこれを経由することで、
// トランザクションの有無によらず同じ実装が使い回せる。
func (b *baseRepository) getDB(ctx context.Context) sqlx.ExtContext {
	if tx, ok := getTx(ctx); ok {
		return tx
	}
	return b.db
}
