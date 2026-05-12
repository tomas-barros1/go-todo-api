package routes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/tomas-barros1/go-todo-api/handlers"
)

func RegisterRoutes(app *fiber.App, h *handlers.Handler) {
	api := app.Group("/api")

	registerTodoRoutes(api, h)
	registerAuthRoutes(api, h)
}
