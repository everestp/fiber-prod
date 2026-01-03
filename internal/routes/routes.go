package routes

import (
	"github.com/everestp/fiber-prod/internal/handlers"
	"github.com/gofiber/fiber/v2"
)

func Register(app *fiber.App, todoHandler *handlers.TodoHandler) {
	api := app.Group("/api")
	api.Get("/todos", todoHandler.GetTodos)
}
