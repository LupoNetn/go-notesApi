package main

import (
	"fmt"
	"log"
	"notes-api/internal/config"
	"notes-api/internal/db"
	"notes-api/internal/server"
)


func main() {
    cfg, err := config.Load()
	if err != nil {
		log.Fatal("Config error")
	}

	client, database, err := db.ConnectDb(cfg)
	if err != nil {
		log.Fatalf("db error: %v", err)
	}

	defer func() {
		if err := db.Disconnect(client); err != nil {
			log.Printf("mongo disconnect error: %v", err)
		}
	}()

	router := server.NewRouter(database)

	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	if err := router.Run(addr); err != nil {
		log.Fatalf("server failed")
	}
} 