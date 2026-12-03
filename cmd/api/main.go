package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
	"github.com/mvaydev/go-crud/internal/apis"
	"github.com/mvaydev/go-crud/internal/config"
	"github.com/mvaydev/go-crud/internal/repository"
	"github.com/mvaydev/go-crud/internal/service"
	"github.com/mvaydev/go-crud/internal/utils"
	"go.uber.org/zap"
	_ "modernc.org/sqlite"
)

type structValidator struct {
	validate *validator.Validate
}

func (v *structValidator) Validate(out any) error {
	return v.validate.Struct(out)
}

func main() {
	cfg := config.NewConfig()
	db, err := sqlx.Connect(cfg.DBDriver, cfg.DBString)

	logger, _ := zap.NewProduction()
	defer logger.Sync()

	if err != nil {
		logger.Fatal("Cannot connect to database", zap.Error(err))
	}

	defer db.Close()

	app := fiber.New(fiber.Config{
		StructValidator: &structValidator{validate: validator.New()},
		ErrorHandler:    utils.NewJSONErrorHandler(logger),
	})

	postRepository := repository.NewSQLitePostRepository(db)
	postService := service.NewPostService(postRepository)
	postHandler := apis.NewPostHandler(postService, logger)
	postGroup := app.Group("/post")
	postGroup.Get("/", postHandler.HandleGetAll)
	postGroup.Get("/:id", postHandler.HandleGetByID)
	postGroup.Post("/", postHandler.HandleCreatePost)

	// Start server in a goroutine
	go func() {
		logger.Info("Server started")
		if err := app.Listen(cfg.Host); err != nil {
			logger.Error("Starting server", zap.Error(err))
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")
	if err := app.Shutdown(); err != nil {
		logger.Fatal("Server shutdown failed", zap.Error(err))
	}
	logger.Info("Server stopped gracefully")
}
