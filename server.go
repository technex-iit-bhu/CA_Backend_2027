package main

import (
	"CA_Portal_backend/config"
	"CA_Portal_backend/database"
	"CA_Portal_backend/router"
	"log"
	"os"
)

func main() {
	if config.Config("JWT_SECRET") == "" {
		log.Fatal("JWT_SECRET is not configured")
	}
	if err := database.Init(); err != nil {
		log.Fatal("unable to connect to database: ", err)
	}
	defer database.Disconnect()

	app := router.NewApp()

	port := os.Getenv("PORT")
	if port == "" {
		port = "6969"
	}
	log.Println("Server starting on port " + port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatal("server error: ", err)
	}
}
