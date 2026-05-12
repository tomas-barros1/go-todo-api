package routes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/tomas-barros1/go-todo-api/handlers"
)

func registerAuthRoutes(api fiber.Router, h *handlers.Handler) {
	publicRoutes := api.Group("/auth")

	publicRoutes.Post("/register", h.CreateUser)
	publicRoutes.Post("/login", h.LoginUser)
}
