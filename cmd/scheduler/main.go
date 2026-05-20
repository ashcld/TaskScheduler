package main

import (
	"log"
	"os"

	"github.com/ashcld/FinalProject.git/internal/config"
	"github.com/ashcld/FinalProject.git/internal/server"
	"github.com/ashcld/FinalProject.git/internal/storage"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags|log.Lshortfile)

	cfg := config.MustLoad()

	database, err := storage.NewStorage(cfg.DBPath)
	if err != nil {
		logger.Fatalf("critical database error: %v", err)
	}
	defer database.Close()

	logger.Println("database initialization complete")

	serv := server.CreateServer(logger, cfg, database)

	logger.Printf("server started on :%s", cfg.Port)

	if err := serv.Start(); err != nil {
		logger.Fatal(err)
	}
}
