package main

import (
	"context"
	"log"
	"os"
	"sample-tx-usecase-layer/internal/handler"
	"sample-tx-usecase-layer/internal/infra"
	"sample-tx-usecase-layer/internal/usecase"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	_ "github.com/lib/pq"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/todo?sslmode=disable"
	}

	db, err := connectDB(dsn)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer db.Close()

	// 依存性の組み立て（DI）
	txm := infra.NewTxManager(db)
	taskRepo := infra.NewTaskRepository(db)
	logRepo := infra.NewCompletionLogRepository(db)

	uc := usecase.NewTaskUsecase(taskRepo, logRepo, txm)
	h := handler.NewTaskHandler(uc)

	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	e.GET("/tasks", h.ListTasks)
	e.POST("/tasks", h.CreateTask)
	e.PATCH("/tasks/:id/complete", h.CompleteTask)

	e.Logger.Fatal(e.Start(":8080"))
}

func connectDB(dsn string) (*sqlx.DB, error) {
	db, err := sqlx.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}
	return db, nil
}
