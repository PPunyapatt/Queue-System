package repository

import (
	"context"

	"github.com/redis/go-redis/v9"
)

type queueRepository struct {
	rdb *redis.Client
}

type QueueReportory interface {
	GetCurrentIndexIncr(ctx context.Context) (int, error)
	GetCurrentIndex(ctx context.Context) (int, error)
	ResetCurrentIndex(ctx context.Context) error
}

func NewQueueRepository(rdb *redis.Client) QueueReportory {
	return &queueRepository{rdb}
}
