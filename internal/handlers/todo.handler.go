package handlers

import (
	"github.com/everestp/fiber-prod/internal/services"
	"github.com/gofiber/fiber/v2"
)

type TodoHandler struct {
	service *services.TodoService
}

func NewTodoHandler(service *services.TodoService) *TodoHandler {
	return &TodoHandler{service}
}

func (h *TodoHandler) GetTodos(c *fiber.Ctx) error {
	todos, err := h.service.GetTodos()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(todos)
}
