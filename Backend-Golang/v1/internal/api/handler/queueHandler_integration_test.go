package handler_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/PPunyapatt/Queue-System/v1/internal/api/handler"
	"github.com/PPunyapatt/Queue-System/v1/internal/helper"
	repository "github.com/PPunyapatt/Queue-System/v1/internal/repository/Mock"
	"github.com/PPunyapatt/Queue-System/v1/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/mock"
	"gopkg.in/go-playground/assert.v1"
)

type testCase struct {
	name        string
	currIdxIncr int
	expected    string
}

func TestGetQueueIncrIntegrationService(t *testing.T) {
	cases := []testCase{
		{name: "[Test] GetQueueIncr Integration success : idx = 1", currIdxIncr: 1, expected: "A0"},
		{name: "GetQueueIncr Integration success : idx = 11", currIdxIncr: 11, expected: "B0"},
		{name: "GetQueueIncr Integration success : idx = 260", currIdxIncr: 260, expected: "Z9"},
	}

	for _, i := range cases {
		t.Run(i.name, func(t *testing.T) {
			app := fiber.New()
			qRepo := repository.NewQueueRepositoryMock()
			qRepo.On("GetCurrentIndexIncr", mock.Anything).Return(i.currIdxIncr, nil)

			qService := service.NewQueueService(qRepo)
			qHandler := handler.ServiceNew(qService)

			app.Get("/queue/increase", qHandler.GetQueueIncr)

			req := httptest.NewRequest("GET", "/queue/increase", bytes.NewBuffer([]byte(nil)))
			req.Header.Set("Content-Type", "application/json")

			resp, _ := app.Test(req)
			assert.Equal(t, 200, resp.StatusCode)
		})
	}

	t.Run("Get Queue Incr Handler failed (Integration test)", func(t *testing.T) {
		app := fiber.New()
		qRepo := repository.NewQueueRepositoryMock()
		qRepo.On("GetCurrentIndexIncr", mock.Anything).Return(
			0,
			helper.ErrorQueueIsFull,
		)

		qService := service.NewQueueService(qRepo)
		qHandler := handler.ServiceNew(qService)

		app.Get("/queue/increase", qHandler.GetQueueIncr)

		req := httptest.NewRequest("GET", "/queue/increase", bytes.NewBuffer([]byte(nil)))
		req.Header.Set("Content-Type", "application/json")

		resp, _ := app.Test(req)
		assert.Equal(t, http.StatusConflict, resp.StatusCode)
	})
}
