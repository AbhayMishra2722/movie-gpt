package main

import (
	"log"
	"net/http"

	"moviegpt/internal/config"
	"moviegpt/internal/controllers"
	"moviegpt/internal/database"
	"moviegpt/internal/routes"
)

func main() {
	cfg := config.LoadConfig()

	// Init templates FIRST
	controllers.InitTemplates()

	// DB connect
	err := database.Connect(cfg.MongoURI)
	if err != nil {
		log.Fatal("DB connection failed:", err)
	}

	r := routes.Setup(cfg)

	log.Println("Server running on port", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}
