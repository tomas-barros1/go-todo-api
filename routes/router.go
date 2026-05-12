package routes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/tomas-barros1/go-todo-api/handlers"
)

func RegisterRoutes(app *fiber.App, h *handlers.Handler) {
	api := app.Group("/api")

	api.Get("/todos", h.GetTodos)
	api.Get("/todos/:id", h.GetTodoById)
	api.Post("/todos", h.CreateTodo)
	api.Put("/todos/:id", h.UpdateTodo)
	api.Delete("/todos/:id", h.DeleteTodo)
}
