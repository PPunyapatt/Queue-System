package service

import (
	"context"

	"github.com/PPunyapatt/Queue-System/v1/internal/constant"
	"github.com/PPunyapatt/Queue-System/v1/internal/repository"
)

type queueService struct {
	queueRepo repository.QueueReportory
}

type QueueService interface {
	GetQueueIncr(ctx context.Context) (*constant.Queue, error)
	GetQueue(ctx context.Context) (string, error)
	ClearQueue(ctx context.Context) error
}

func NewQueueService(queueRepo repository.QueueReportory) QueueService {
	return &queueService{queueRepo}
}
