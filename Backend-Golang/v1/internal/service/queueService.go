package service

import (
	"context"
	"fmt"
	"time"

	"github.com/PPunyapatt/Queue-System/v1/internal/constant"
)

func (q *queueService) GetQueueIncr(ctx context.Context) (*constant.Queue, error) {
	curr_idx, err := q.queueRepo.GetCurrentIndexIncr(ctx)
	if err != nil {
		return nil, err
	}

	letter := rune('A' + ((curr_idx - 1) / 10))
	digigt := (curr_idx - 1) % 10
	queueNumber := fmt.Sprintf("%c%d", letter, digigt)

	queue := &constant.Queue{
		QueueNumber: queueNumber,
		CreatedAt:   time.Now().UTC(),
	}

	return queue, nil
}

func (q *queueService) GetQueue(ctx context.Context) (string, error) {
	curr_idx, err := q.queueRepo.GetCurrentIndex(ctx)
	if err != nil {
		return "", err
	}

	if curr_idx == 0 {
		return "00", nil
	}

	letter := rune('A' + ((curr_idx - 1) / 10))
	digigt := (curr_idx - 1) % 10
	queueNumber := fmt.Sprintf("%c%d", letter, digigt)

	return queueNumber, nil
}

func (q *queueService) ClearQueue(ctx context.Context) error {
	err := q.queueRepo.ResetCurrentIndex(ctx)
	if err != nil {
		return err
	}
	return nil
}
