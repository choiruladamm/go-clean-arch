package main

import (
	"flag"
	"os"

	"github.com/choiruladamm/go-clean-arch/internal/config"
	"github.com/choiruladamm/go-clean-arch/internal/delivery/http"
	"github.com/choiruladamm/go-clean-arch/internal/entity"
	"github.com/choiruladamm/go-clean-arch/internal/repository"
	"github.com/choiruladamm/go-clean-arch/internal/usecase"

	"github.com/joho/godotenv"
)

func main() {
	envFile := flag.String("env", ".env", "path to .env file")
	flag.Parse()

	if _, err := os.Stat(*envFile); err == nil {
		_ = godotenv.Load(*envFile)
	}

	cfg := config.New(".env")
	logger := config.NewLogger(cfg.Logger)
	logger.Info("Starting application")

	db, err := config.NewDB(cfg, logger)
	if err != nil {
		logger.Fatalf("Failed to connect to database: %v", err)
	}

	if err := db.AutoMigrate(&entity.User{}, &entity.Bookmark{}, &entity.Tag{}); err != nil {
		logger.Fatalf("Failed to migrate database: %v", err)
	}
	logger.Info("Database migration completed")

	userRepo := repository.NewUserRepository(db)
	userUC := usecase.NewUserUseCase(
		userRepo,
		cfg.JWT.Secret,
		cfg.JWT.ExpiresIn,
	)
	userHandler := http.NewUserHandler(userUC, cfg.JWT.Secret)

	bookmarkRepo := repository.NewBookmarkRepository(db)
	tagRepo := repository.NewTagRepository(db)
	bookmarkUC := usecase.NewBookmarkUseCase(bookmarkRepo, tagRepo)
	tagUC := usecase.NewTagUseCase(tagRepo)
	bookmarkHandler := http.NewBookmarkHandler(bookmarkUC)
	tagHandler := http.NewTagHandler(tagUC)

	router := http.NewRouter(userHandler, bookmarkHandler, tagHandler, cfg.JWT.Secret)
	router.SetupRoutes()

	address := cfg.App.GetServerAddress()
	logger.Infof("Server running on %s", address)
	if err := router.Listen(address); err != nil {
		logger.Fatalf("Failed to start server: %v", err)
	}
}