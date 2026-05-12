package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/tomas-barros1/go-todo-api/config"
	"github.com/tomas-barros1/go-todo-api/middlewares"
	"github.com/tomas-barros1/go-todo-api/models"
	"github.com/tomas-barros1/go-todo-api/utils"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var testTimeout = fiber.TestConfig{Timeout: 3 * time.Second}

func setupTest() (*fiber.App, *Handler, error) {
	config.Cfg.SecretKey = "test-secret-key-for-jwt"
	utils.SecretKey = []byte(config.Cfg.SecretKey)

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		return nil, nil, err
	}

	db.AutoMigrate(&models.Todo{}, &models.User{})

	handler := &Handler{DB: db}

	app := fiber.New()
	api := app.Group("/api")

	auth := api.Group("/auth")
	auth.Post("/register", handler.CreateUser)
	auth.Post("/login", handler.LoginUser)

	todos := api.Group("/todos", middlewares.Protected)
	todos.Get("/", handler.GetTodos)
	todos.Get("/:id", handler.GetTodoById)
	todos.Post("/", handler.CreateTodo)
	todos.Put("/:id", handler.UpdateTodo)
	todos.Delete("/:id", handler.DeleteTodo)

	return app, handler, nil
}

func authToken(app *fiber.App, username, password string) (string, error) {
	body, _ := json.Marshal(map[string]string{
		"username": username,
		"password": password,
	})
	req, _ := http.NewRequest("POST", "/api/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, testTimeout)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	return result["token"].(string), nil
}
