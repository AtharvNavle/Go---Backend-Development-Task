package main

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"user-age-api/config"
	"user-age-api/internal/logger"
	"user-age-api/internal/repository"
	"user-age-api/internal/routes"
	"user-age-api/internal/service"
)

func main() {
	cfg := config.Load()

	if err := logger.Init(); err != nil {
		log.Fatal("failed to initialize logger:", err)
	}
	defer logger.Log.Sync()

	db, err := sql.Open("postgres", buildDSN(cfg))
	if err != nil {
		logger.Log.Fatal("failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		logger.Log.Fatal("failed to ping database", zap.Error(err))
	}

	logger.Log.Info("database connection established")

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)

	app := fiber.New()

	routes.SetupRoutes(app, userService, logger.Log)

	logger.Log.Info("server starting", zap.String("port", cfg.Port))
	if err := app.Listen(":" + cfg.Port); err != nil {
		logger.Log.Fatal("server failed to start", zap.Error(err))
	}
}

func buildDSN(cfg *config.Config) string {
	return "host=" + cfg.DBHost +
		" port=" + cfg.DBPort +
		" user=" + cfg.DBUser +
		" password=" + cfg.DBPassword +
		" dbname=" + cfg.DBName +
		" sslmode=disable"
}
