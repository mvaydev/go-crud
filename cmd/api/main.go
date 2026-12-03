package main

import (
	"errors"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
	"github.com/mvaydev/go-crud/internal/config"
	"github.com/mvaydev/go-crud/internal/handler"
	"github.com/mvaydev/go-crud/internal/repository/sqlite"
	"github.com/mvaydev/go-crud/internal/service"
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
		ErrorHandler: func(ctx fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			message := "Internal Server Error"

			var e *fiber.Error
			if errors.As(err, &e) && e != nil {
				code = e.Code
				message = e.Message
			} else {
				logger.Error(
					"unhandled error",
					zap.String("path", ctx.Path()),
					zap.String("method", ctx.Method()),
					zap.Error(err),
				)
			}

			return ctx.Status(code).JSON(fiber.Map{
				"error": message,
			})
		},
	})

	postRepository := sqlite.NewPostRepository(db)
	postService := service.NewPostService(postRepository)
	postHandler := handler.NewPostHandler(postService)
	postGroup := app.Group("/post")
	postGroup.Get("/", postHandler.HandleGetAll)
	postGroup.Get("/:id", postHandler.HandleGetByID)
	postGroup.Post("/", postHandler.HandleCreatePost)
	postGroup.Delete("/:id", postHandler.HandleDeleteByID)
	postGroup.Patch("/:id", postHandler.HandleUpdatePost)

	// Start server in a goroutine
	go func() {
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
