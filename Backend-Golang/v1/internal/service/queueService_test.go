package service_test

import (
	"testing"

	"github.com/PPunyapatt/Queue-System/v1/internal/helper"
	repository "github.com/PPunyapatt/Queue-System/v1/internal/repository/Mock"
	"github.com/PPunyapatt/Queue-System/v1/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type testCase struct {
	name        string
	currIdxIncr int
	expected    string
}

func TestGetQueueIncr(t *testing.T) {
	cases := []testCase{
		{name: "GetQueueIncr service success : idx = 1", currIdxIncr: 1, expected: "A0"},
		{name: "GetQueueIncr service success : idx = 2", currIdxIncr: 11, expected: "B0"},
		{name: "GetQueueIncr service success : idx = 260", currIdxIncr: 260, expected: "Z9"},
	}

	for _, i := range cases {
		t.Run(i.name, func(t *testing.T) {
			mockRepo := repository.NewQueueRepositoryMock()
			svc := service.NewQueueService(mockRepo)

			mockRepo.On("GetCurrentIndexIncr", mock.Anything).Return(i.currIdxIncr, nil)

			data, err := svc.GetQueueIncr(t.Context())

			assert.NoError(t, err)
			assert.Equal(t, i.expected, data.QueueNumber)
		})
	}

	t.Run("GetQueueIncr service failed", func(t *testing.T) {
		mockRepo := repository.NewQueueRepositoryMock()
		svc := service.NewQueueService(mockRepo)

		mockRepo.On("GetCurrentIndexIncr", mock.Anything).Return(261, helper.ErrorQueueIsFull)

		_, err := svc.GetQueueIncr(t.Context())

		assert.Error(t, err)
		assert.ErrorIs(t, err, helper.ErrorQueueIsFull)
	})

}

func GetCurrentIndex(t *testing.T) {
	cases := []testCase{
		{name: "GetQueue service success : idx = 1", currIdxIncr: 1, expected: "A1"},
		{name: "GetQueue service success : idx = 2", currIdxIncr: 11, expected: "B0"},
		{name: "GetQueue service success : idx = 260", currIdxIncr: 260, expected: "Z9"},
	}

	for _, i := range cases {
		t.Run(i.name, func(t *testing.T) {
			mockRepo := repository.NewQueueRepositoryMock()
			svc := service.NewQueueService(mockRepo)

			mockRepo.On("GetCurrentIndex", mock.Anything).Return(i.currIdxIncr, nil)

			data, err := svc.GetQueueIncr(t.Context())

			assert.NoError(t, err)
			assert.Equal(t, i.expected, data.QueueNumber)
		})
	}

}

func TestClearQueue(t *testing.T) {
	t.Run("ClearQueue service success", func(t *testing.T) {
		mockRepo := repository.NewQueueRepositoryMock()
		svc := service.NewQueueService(mockRepo)

		mockRepo.On("ResetCurrentIndex", mock.Anything).Return(nil)

		err := svc.ClearQueue(t.Context())

		assert.NoError(t, err)
	})
}
