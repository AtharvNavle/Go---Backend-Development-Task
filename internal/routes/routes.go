package routes

import (
	"user-age-api/internal/handler"
	"user-age-api/internal/middleware"
	"user-age-api/internal/service"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

func SetupRoutes(app *fiber.App, userService *service.UserService, logger *zap.Logger) {
	userHandler := handler.NewUserHandler(userService, logger)

	app.Use(middleware.RequestIDMiddleware())
	app.Use(middleware.RequestDurationMiddleware(logger))

	api := app.Group("/users")
	{
		api.Post("", userHandler.Create)
		api.Get("/:id", userHandler.GetByID)
		api.Get("", userHandler.List)
		api.Put("/:id", userHandler.Update)
		api.Delete("/:id", userHandler.Delete)
	}
}
