package handlers

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/tomas-barros1/go-todo-api/dtos"
	"github.com/tomas-barros1/go-todo-api/models"
	"github.com/tomas-barros1/go-todo-api/utils"
	"golang.org/x/crypto/bcrypt"
)

func (h Handler) CreateUser(c fiber.Ctx) error {
	var user models.User

	if err := c.Bind().Body(&user); err != nil {
		return c.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{
			"error": "Dados inválidos",
		})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(user.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Erro ao processar senha",
		})
	}

	user.Password = string(hashedPassword)

	if err := h.DB.Create(&user).Error; err != nil {
		return c.Status(http.StatusConflict).JSON(fiber.Map{
			"error": "Usuário já existe",
		})
	}

	token, err := utils.GenerateJWT(user.ID, user.Username)

	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Erro ao gerar token",
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"token": token,
	})
}

func (h Handler) LoginUser(c fiber.Ctx) error {
	var dto dtos.LoginDto

	if err := c.Bind().Body(&dto); err != nil {
		return c.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{
			"error": "Dados inválidos!",
		})
	}

	var user models.User

	result := h.DB.Where("username= ?", dto.Username).First(&user)

	if result.Error != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error": "Credenciais inválidas",
		})
	}

	err := bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(dto.Password),
	)

	if err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error": "Credenciais inválidas",
		})
	}

	token, err := utils.GenerateJWT(user.ID, user.Username)

	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Erro ao gerar token",
		})
	}

	return c.JSON(fiber.Map{
		"token": token,
	})

}
