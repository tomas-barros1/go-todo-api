package routes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/tomas-barros1/go-todo-api/handlers"
	"github.com/tomas-barros1/go-todo-api/middlewares"
)

func RegisterRoutes(app *fiber.App, h *handlers.Handler) {
	api := app.Group("/api")

	protectedRoutes := api.Group("/todos", middlewares.Protected)

	protectedRoutes.Get("/", h.GetTodos)
	protectedRoutes.Get("/:id", h.GetTodoById)
	protectedRoutes.Post("/", h.CreateTodo)
	protectedRoutes.Put("/:id", h.UpdateTodo)
	protectedRoutes.Delete("/:id", h.DeleteTodo)

	publicRoutes := api.Group("/auth")

	publicRoutes.Post("/register", h.CreateUser)
	publicRoutes.Post("/login", h.LoginUser)
}
