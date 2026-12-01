package main

import (
	"log"

	"github.com/jmoiron/sqlx"
	"github.com/mvaydev/go-crud/internal/config"
	_ "modernc.org/sqlite"
)

func main() {
	cfg := config.NewConfig()
	db, err := sqlx.Connect(cfg.DBDriver, cfg.DBString)

	if err != nil {
		log.Fatalln(err)
	}

	defer db.Close()

	log.Println("Hello, World!")
}
