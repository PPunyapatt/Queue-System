package server

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/PPunyapatt/Queue-System/v1/internal/api/handler"
	"github.com/PPunyapatt/Queue-System/v1/internal/pkg/config"
	"github.com/PPunyapatt/Queue-System/v1/internal/pkg/redis"
	"github.com/PPunyapatt/Queue-System/v1/internal/repository"
	"github.com/PPunyapatt/Queue-System/v1/internal/service"
)

func Run() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	cfg, err := config.SetUpEnv()
	if err != nil {
		return err
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	slog.SetDefault(logger)

	rdb := redis.InitRedis(cfg)
	repository := repository.NewQueueRepository(rdb)
	service := service.NewQueueService(repository)
	handler := handler.ServiceNew(service)

	MapRoutes(ctx, handler)

	return nil
}
