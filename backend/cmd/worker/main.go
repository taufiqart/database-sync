package main

import (
	"log"

	"database-sync/internal/config"
	"database-sync/internal/model"
	"database-sync/internal/scheduler"
	"database-sync/internal/worker"

	"github.com/hibiken/asynq"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func main() {
	cfg := config.Load()

	db, err := gorm.Open(sqlite.Open(cfg.DSN()), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Warn),
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	model.AutoMigrate(db)

	asynqConn := asynq.RedisClientOpt{Addr: cfg.RedisAddr}
	srv := asynq.NewServer(asynqConn, asynq.Config{
		Concurrency: 5,
	})

	w := worker.New(cfg, db)
	w.Start()

	mux := asynq.NewServeMux()
	mux.HandleFunc(scheduler.TypeSyncExecute, w.HandleSyncExecution)

	log.Println("Worker starting...")
	if err := srv.Run(mux); err != nil {
		log.Fatalf("Failed to start worker: %v", err)
	}
}
