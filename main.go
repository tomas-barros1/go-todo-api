package main

import (
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"
	"github.com/tomas-barros1/go-todo-api/config"
	"github.com/tomas-barros1/go-todo-api/db"
	"github.com/tomas-barros1/go-todo-api/handlers"
	"github.com/tomas-barros1/go-todo-api/routes"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using system environment variables")
	}

	if err := config.Load(); err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	app := fiber.New()

	database, err := db.Connect()
	if err != nil {
		log.Fatal(err)
	}

	handler := handlers.Handler{
		DB: database,
	}

	routes.RegisterRoutes(app, &handler)

	log.Fatal(app.Listen(":3000"))
}
