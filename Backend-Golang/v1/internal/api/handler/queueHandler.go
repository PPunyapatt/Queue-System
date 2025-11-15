package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/PPunyapatt/Queue-System/v1/internal/constant"
	"github.com/PPunyapatt/Queue-System/v1/internal/helper"
	"github.com/gofiber/fiber/v2"
)

func (c *ApiHandler) GetQueueIncr(ctx *fiber.Ctx) error {
	context_, cancel := context.WithTimeout(ctx.Context(), time.Second*10)
	defer cancel()

	data, err := c.QueueService.GetQueueIncr(context_)
	if err != nil {
		return helper.RespondHttpError(ctx, err)
	}

	return ctx.Status(http.StatusOK).JSON(constant.DataResponse{
		StatusCode: http.StatusOK,
		Data:       data,
		Message:    "Data retrieved",
	})
}

func (c *ApiHandler) GetQueue(ctx *fiber.Ctx) error {
	context_, cancel := context.WithTimeout(ctx.Context(), time.Second*10)
	defer cancel()

	data, err := c.QueueService.GetQueue(context_)
	if err != nil {
		return helper.RespondHttpError(ctx, err)
	}

	return ctx.Status(http.StatusOK).JSON(constant.DataResponse{
		StatusCode: http.StatusOK,
		Data:       data,
		Message:    "Data retrieved",
	})
}

func (c *ApiHandler) ClearQueue(ctx *fiber.Ctx) error {
	context_, cancel := context.WithTimeout(ctx.Context(), time.Second*10)
	defer cancel()

	err := c.QueueService.ClearQueue(context_)
	if err != nil {
		return helper.RespondHttpError(ctx, err)
	}

	return ctx.Status(http.StatusOK).JSON(constant.StatusResponse{
		StatusCode: http.StatusOK,
		Message:    "Clear queue success",
	})
}
