package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MaksimovYuriy/ITPS/internal/config"
	"github.com/MaksimovYuriy/ITPS/internal/controller/restapi"
	v1 "github.com/MaksimovYuriy/ITPS/internal/controller/restapi/v1"
	"github.com/MaksimovYuriy/ITPS/pkg/logger"
	"github.com/MaksimovYuriy/ITPS/pkg/storage/postgres"
	"github.com/joho/godotenv"
)

func Run() error {
	// Контекст
	appCtx, appCancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer appCancel()
	// Конфиг
	// При локальном запуске читаем .env; в Compose окружение уже задано.
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("load .env: %w", err)
	}
	// Инициализация объекта структуры
	config, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// Логгер
	logger, file, err := logger.New(config.Log.File)
	if err != nil {
		return fmt.Errorf("initialize logger: %w", err)
	}
	defer file.Close()

	// База данных
	db, err := postgres.New(config.DB)
	if err != nil {
		logger.Error("database initialization failed", "error", err)
		return fmt.Errorf("initialize database: %w", err)
	}
	defer db.Close()
	logger.Info("database initialization successful")

	// Репозитории
	// Юзкейсы

	// Сервер
	controller := v1.NewController()
	router := restapi.NewRouter(controller)
	server := restapi.NewServer(config.HTTP, router)
	apiErrors := make(chan error, 1)
	go func() {
		logger.Info("API started", config.HTTP.Address, config.HTTP.Port)
		apiErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-apiErrors:
		return err
	case <-appCtx.Done():
		logger.Info("API shutting sown")
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return err
	}
	logger.Info("API stopped")
	return nil
}
