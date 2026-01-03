package server

import (
	"os"

	"github.com/everestp/fiber-prod/internal/config"
	"github.com/everestp/fiber-prod/internal/database"
	"github.com/everestp/fiber-prod/internal/handlers"
	"github.com/everestp/fiber-prod/internal/repositories"
	"github.com/everestp/fiber-prod/internal/routes"
	"github.com/everestp/fiber-prod/internal/services"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func Start() {
	config.LoadEnv()

	app := fiber.New()
	app.Use(cors.New())

	db := database.ConnectMongo()

	repo := repositories.NewTodoRepository(db)
	service := services.NewTodoService(repo)
	handler := handlers.NewTodoHandler(service)

	routes.Register(app, handler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}

	app.Listen(":" + port)
}
