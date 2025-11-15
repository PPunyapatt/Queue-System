package repository

import (
	"context"
	"log/slog"
	"strconv"

	"github.com/PPunyapatt/Queue-System/v1/internal/helper"
)

func (q *queueRepository) GetCurrentIndexIncr(ctx context.Context) (int, error) {
	script := `
	local val = redis.call("GET", KEYS[1])
	if not val then
		val = 0
	else
		val = tonumber(val)
	end

	if val >= tonumber(ARGV[1]) then
		return -1
	end

	val = redis.call("INCR", KEYS[1])
	return val
	`

	res, err := q.rdb.Eval(ctx, script, []string{"curr_idx"}, 260).Int()
	if err != nil {
		slog.Error(
			"Error from GetCurrentIndex Repository",
			"err", err.Error(),
		)
		return 0, err
	}

	if res == -1 {
		return 0, helper.ErrorQueueIsFull
	}
	return res, nil
}

func (q *queueRepository) ResetCurrentIndex(ctx context.Context) error {
	err := q.rdb.Set(ctx, "curr_idx", 0, 0).Err()
	if err != nil {
		slog.Error(
			"Error from ResetCurrentIndex Repository",
			"err", err.Error(),
		)
		return err
	}
	return nil
}

func (q *queueRepository) GetCurrentIndex(ctx context.Context) (int, error) {
	val, err := q.rdb.Get(ctx, "curr_idx").Result()
	if err != nil {
		return 0, err
	}

	curr_idx, err := strconv.Atoi(val)
	if err != nil {
		return 0, err
	}
	return curr_idx, nil
}
