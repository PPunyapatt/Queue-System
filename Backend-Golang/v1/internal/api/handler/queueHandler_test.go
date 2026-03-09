package handler_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/PPunyapatt/Queue-System/v1/internal/api/handler"
	"github.com/PPunyapatt/Queue-System/v1/internal/constant"
	"github.com/PPunyapatt/Queue-System/v1/internal/helper"
	service "github.com/PPunyapatt/Queue-System/v1/internal/service/Mock"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/mock"
	"gopkg.in/go-playground/assert.v1"
)

func TestGetQueueIncrHandler(t *testing.T) {
	t.Run("Get Queue Incr Handler success", func(t *testing.T) {
		app := fiber.New()

		mockSvc := service.NewQueueServiceMock()
		h := handler.ServiceNew(mockSvc)

		app.Get("/queue/increase", h.GetQueueIncr)

		mockSvc.On("GetQueueIncr", mock.Anything).
			Return(
				&constant.Queue{QueueNumber: "A0", CreatedAt: time.Now()},
				nil,
			)

		req := httptest.NewRequest("GET", "/queue/increase", bytes.NewBuffer([]byte(nil)))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)

		assert.Equal(t, 200, resp.StatusCode)
	})

	t.Run("Get Queue Incr Handler failed", func(t *testing.T) {
		app := fiber.New()
		mockSvc := service.NewQueueServiceMock()
		h := handler.ServiceNew(mockSvc)

		app.Get("/queue/increase", h.GetQueueIncr)

		mockSvc.On("GetQueueIncr", mock.Anything).
			Return(
				(*constant.Queue)(nil),
				helper.ErrorQueueIsFull,
			)

		req := httptest.NewRequest("GET", "/queue/increase", bytes.NewBuffer([]byte(nil)))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)
		assert.Equal(t, http.StatusConflict, resp.StatusCode)
	})

}
