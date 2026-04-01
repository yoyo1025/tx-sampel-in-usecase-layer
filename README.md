# sample-tx-usecase-layer

クリーンアーキテクチャにおけるトランザクション制御パターンのサンプル実装です。
Zenn 記事「usecase 層でトランザクションを制御する Go のパターン」のコードサンプルです。

## ディレクトリ構成

```
.
├── internal/
│   ├── domain/                        # エンティティ・リポジトリインターフェース
│   │   ├── task.go
│   │   └── repository.go
│   ├── usecase/                       # ユースケース・TxManager インターフェース
│   │   ├── transaction.go
│   │   └── task.go
│   ├── infra/                         # DB 実装（sqlx）・TxManager 実装
│   │   ├── transaction.go             # txKey / withTx / getTx / DoInTx
│   │   ├── base_repository.go         # getDB ヘルパー（tx/db フォールバック）
│   │   ├── task_repository.go
│   │   └── completion_log_repository.go
│   └── handler/                       # HTTP ハンドラ
│       └── task.go
├── cmd/
│   └── main.go
├── db/
│   └── init.sql                       # テーブル定義
└── compose.yml
```

## 起動手順

```bash
docker compose up -d
```

app（Go）と postgres の両コンテナが起動します。
postgres の healthcheck が通ってから app が起動するため、接続エラーは起きません。

ログを確認したい場合は以下を実行してください。

```bash
docker compose logs -f app
```

---

## 動作確認（curl）

### タスクを作成する

```bash
curl -s -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"title": "Go の記事を書く"}' | jq .
```

```json
{
  "id": 1,
  "title": "Go の記事を書く",
  "status": "pending",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

### タスク一覧を取得する（トランザクション不要）

```bash
curl -s http://localhost:8080/tasks | jq .
```

### タスクを完了にする（トランザクション使用）

`{id}` を作成したタスクの ID に置き換えてください。

```bash
curl -s -X PATCH http://localhost:8080/tasks/1/complete \
  -H "Content-Type: application/json" \
  -d '{"memo": "draft を書き終えた"}' | jq .
```

```json
{
  "id": 1,
  "title": "Go の記事を書く",
  "status": "completed",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:01:00Z"
}
```

内部では以下が **ひとつのトランザクション** で実行されます。

1. `tasks` テーブルのステータスを `completed` に UPDATE
2. `completion_logs` テーブルに完了ログを INSERT
3. 更新後のタスクを SELECT して返す

---

## このパターンのポイント

### ① context を介した tx の透過的な伝播

`infra/transaction.go` の `DoInTx` が tx を context に埋め込み、
各リポジトリが `baseRepository.getDB` 経由で取り出します。

```
DoInTx
  └─ withTx(ctx, tx)  ← tx を ctx に埋め込む
       └─ fn(ctx)
            └─ taskRepo.UpdateStatus(ctx, ...)
                 └─ baseRepository.getDB(ctx)  ← ctx から tx を取り出す
            └─ logRepo.Create(ctx, ...)
                 └─ baseRepository.getDB(ctx)  ← 同じ tx を取り出す
```

### ② usecase 層はトランザクションを意識しない

```go
// CompleteTask はリポジトリを呼ぶだけ。begin/commit/rollback は書かない。
u.txm.DoInTx(ctx, func(ctx context.Context) error {
    u.taskRepo.UpdateStatus(ctx, id, domain.TaskStatusCompleted)
    u.logRepo.Create(ctx, log)
    u.taskRepo.Get(ctx, id)
    return nil
})
```

### ③ tx なしでも同じリポジトリが動く

```go
// ListTasks は DoInTx を使わない。
// getDB は ctx に tx がなければ db にフォールバックする。
func (u *TaskUsecase) ListTasks(ctx context.Context) ([]*domain.Task, error) {
    return u.taskRepo.List(ctx)
}
```

### ④ baseRepository で getDB を一元管理

`getDB` を `baseRepository` に切り出し、各リポジトリが埋め込みで共有します。
リポジトリが増えても `base_repository.go` の1箇所だけ管理すれば済みます。

```go
type baseRepository struct{ db *sqlx.DB }

func (b *baseRepository) getDB(ctx context.Context) sqlx.ExtContext {
    if tx, ok := getTx(ctx); ok {
        return tx
    }
    return b.db
}

// 各リポジトリは埋め込むだけ
type taskRepository struct{ baseRepository }
type completionLogRepository struct{ baseRepository }
```
