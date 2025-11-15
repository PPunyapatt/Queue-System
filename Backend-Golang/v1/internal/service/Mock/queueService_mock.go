package repository

import (
	"context"

	"github.com/PPunyapatt/Queue-System/v1/internal/constant"
	"github.com/stretchr/testify/mock"
)

type MockQueueService struct {
	mock.Mock
}

func NewQueueServiceMock() *MockQueueService {
	return &MockQueueService{}
}

func (m *MockQueueService) GetQueueIncr(ctx context.Context) (*constant.Queue, error) {
	args := m.Called(ctx)
	return args.Get(0).(*constant.Queue), args.Error(1)
}

func (m *MockQueueService) GetQueue(ctx context.Context) (string, error) {
	args := m.Called(ctx)
	return args.Get(0).(string), args.Error(0)
}

func (m *MockQueueService) ClearQueue(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}
