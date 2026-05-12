package main

import (
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/tomas-barros1/go-todo-api/db"
	"github.com/tomas-barros1/go-todo-api/handlers"
	"github.com/tomas-barros1/go-todo-api/routes"
)

func main() {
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
