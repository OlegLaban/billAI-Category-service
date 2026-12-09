package app

import (
	"context"
	"os"

	"github.com/OlegLaban/billAI-Category-service/internal/config"
	"github.com/OlegLaban/billAI-Category-service/internal/service"
	"github.com/OlegLaban/billAI-Category-service/internal/storage/postgres"
	httptransport "github.com/OlegLaban/billAI-Category-service/internal/transport/http"
	"github.com/OlegLaban/billAI-Category-service/internal/transport/http/server"
	logger "github.com/clhupep/simple-logger"
)

func Run(cfg *config.Config) {
	logger := logger.NewLogger(os.Stdout, cfg.MinLevelLogger)
	categoryDB, err := postgres.NewCategoryDb(cfg.PostgresDSN)
	if err != nil {
		logger.Fatal("failed to load DB", err)
	}
	defer categoryDB.Close()
	categoryService := service.NewCategoryService(categoryDB)
	if len(os.Args) == 2 {
		if err = categoryService.AddDefaultCategory(context.Background(), os.Args[1]); err != nil {
			logger.Error("failed to add category", err)
		}
	} else if len(os.Args) > 2 {
		logger.Error("error: should be 1 args: example ./category_service Путешествия")
	} else {
		router := httptransport.NewRouter(categoryService, logger)
		httpServer := server.NewServer(cfg.HttpPort, router, logger)
		if err := httpServer.Start(); err != nil {
			logger.Error("failed to start server", err)
		}
	}
}
