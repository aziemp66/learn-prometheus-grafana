package repository

import (
	"payment-service/domain"
	"time"
)

type PaymentRepository interface {
	Save(payment domain.PaymentRequest) (string, error)
	GetStatus(id string) (string, error)
}

type mockRepo struct{}

func NewPaymentRepository() PaymentRepository {
	return &mockRepo{}
}

func (m *mockRepo) Save(p domain.PaymentRequest) (string, error) {
	// Simulate DB Latency
	time.Sleep(50 * time.Millisecond)
	return "tx_123456789", nil
}

func (m *mockRepo) GetStatus(id string) (string, error) {
	// Simulate DB Latency
	time.Sleep(20 * time.Millisecond)
	return "COMPLETED", nil
}
