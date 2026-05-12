package handlers

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/tomas-barros1/go-todo-api/models"
)

func (h Handler) GetTodos(c fiber.Ctx) error {
	var todos []models.Todo

	if err := h.DB.Find(&todos).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Não foi possível trazer os todos...",
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"todos": todos,
	})
}

func (h Handler) GetTodoById(c fiber.Ctx) error {
	var todo models.Todo

	id := c.Params("id")

	result := h.DB.First(&todo, id)

	if result.Error != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Todo not found",
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"todo": todo,
	})
}

func (h Handler) CreateTodo(c fiber.Ctx) error {
	var todo models.Todo

	if err := c.Bind().Body(&todo); err != nil {
		return c.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{
			"error": "Todo não pode ser criado...",
		})
	}

	result := h.DB.Create(&todo)

	if result.Error != nil {
		return c.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{
			"error": "Erro ao criar todo...",
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"todo": todo,
	})
}

func (h Handler) UpdateTodo(c fiber.Ctx) error {
	id := c.Params("id")

	var todo models.Todo

	result := h.DB.First(&todo, id)

	if result.Error != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Todo not found",
		})
	}

	var updatedData models.Todo

	if err := c.Bind().Body(&updatedData); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Dados inválidos...",
		})
	}

	if err := h.DB.Model(&todo).Updates(updatedData).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Erro ao atualizar todo...",
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"todo": todo,
	})
}

func (h Handler) DeleteTodo(c fiber.Ctx) error {
	id := c.Params("id")

	var todo models.Todo

	result := h.DB.First(&todo, id)

	if result.Error != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Todo not found",
		})
	}

	if err := h.DB.Delete(&todo).Error; err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Erro ao deletar todo...",
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Todo deletado com sucesso",
	})
}

