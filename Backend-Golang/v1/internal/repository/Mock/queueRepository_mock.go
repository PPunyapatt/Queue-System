package repository

import (
	"context"

	"github.com/stretchr/testify/mock"
)

type MockQueueRepository struct {
	mock.Mock
}

func NewQueueRepositoryMock() *MockQueueRepository {
	return &MockQueueRepository{}
}

func (m *MockQueueRepository) GetCurrentIndexIncr(ctx context.Context) (int, error) {
	args := m.Called(ctx)
	return args.Get(0).(int), args.Error(1)
}

func (m *MockQueueRepository) GetCurrentIndex(ctx context.Context) (int, error) {
	args := m.Called(ctx)
	return args.Get(0).(int), args.Error(0)
}

func (m *MockQueueRepository) ResetCurrentIndex(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}
