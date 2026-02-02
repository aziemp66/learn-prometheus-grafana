package service

import (
	"context"
	"payment-service/domain"
	"payment-service/lib"
	"payment-service/repository"
	"payment-service/telemetry"
	"time"
)

type PaymentService interface {
	Process(ctx context.Context, req domain.PaymentRequest) (domain.PaymentResponse, error)
	GetStatus(ctx context.Context, id string) (string, error)
}

type paymentService struct {
	repo repository.PaymentRepository
}

func NewPaymentService(repo repository.PaymentRepository) PaymentService {
	return &paymentService{repo: repo}
}

func (s *paymentService) Process(ctx context.Context, req domain.PaymentRequest) (domain.PaymentResponse, error) {
	var err error
	start := time.Now()
	defer func() {
		telemetry.RecordServiceMetrics(lib.MetricsFeaturePaymentProcess, lib.MetricsStagePaymentService, &err)
		telemetry.RecordLatencyMetrics(lib.MetricsFeaturePaymentProcess, lib.MetricsStagePaymentService, start)
	}()

	// Business Logic: Validate currency, check fraud, etc.
	id, saveErr := s.repo.Save(req)
	if saveErr != nil {
		err = saveErr
		return domain.PaymentResponse{}, saveErr
	}

	return domain.PaymentResponse{TransactionID: id, Status: "PROCESSED"}, nil
}

func (s *paymentService) GetStatus(ctx context.Context, id string) (string, error) {
	var err error
	start := time.Now()
	defer func() {
		telemetry.RecordServiceMetrics(lib.MetricsFeaturePaymentStatus, lib.MetricsStagePaymentService, &err)
		telemetry.RecordLatencyMetrics(lib.MetricsFeaturePaymentStatus, lib.MetricsStagePaymentService, start)
	}()

	status, getErr := s.repo.GetStatus(id)
	if getErr != nil {
		err = getErr
		return "", getErr
	}

	return status, nil
}
