package main

import (
	"github.com/jmoiron/sqlx"
	"github.com/mvaydev/go-crud/internal/config"
	"go.uber.org/zap"
	_ "modernc.org/sqlite"
)

func main() {
	cfg := config.NewConfig()
	db, err := sqlx.Connect(cfg.DBDriver, cfg.DBString)

	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	if err != nil {
		logger.Fatal("cannot connect to database", zap.Error(err))
	}

	defer db.Close()

	logger.Info("Hello, World!")
}
