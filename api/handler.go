package api

import (
	"net/http"
	"payment-service/domain"
	"payment-service/lib"
	"payment-service/service"
	"payment-service/telemetry"
	"time"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	svc service.PaymentService
}

func NewPaymentHandler(svc service.PaymentService) *PaymentHandler {
	return &PaymentHandler{svc: svc}
}

func (h *PaymentHandler) ProcessPayment(c *gin.Context) {
	var err error
	start := time.Now()
	defer func() {
		telemetry.RecordServiceMetrics(lib.MetricsFeaturePaymentProcess, lib.MetricsStagePaymentHandler, &err)
		telemetry.RecordLatencyMetrics(lib.MetricsFeaturePaymentProcess, lib.MetricsStagePaymentHandler, start)
	}()

	var req domain.PaymentRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		err = bindErr
		c.JSON(http.StatusBadRequest, gin.H{"error": bindErr.Error()})
		return
	}

	result, processErr := h.svc.Process(c.Request.Context(), req)
	if processErr != nil {
		err = processErr
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Processing failed"})
		return
	}

	// Success - err remains nil
	c.JSON(http.StatusOK, result)
}

func (h *PaymentHandler) GetStatus(c *gin.Context) {
	var err error
	start := time.Now()
	defer func() {
		telemetry.RecordServiceMetrics(lib.MetricsFeaturePaymentStatus, lib.MetricsStagePaymentHandler, &err)
		telemetry.RecordLatencyMetrics(lib.MetricsFeaturePaymentStatus, lib.MetricsStagePaymentHandler, start)
	}()

	id := c.Param("id")
	status, statusErr := h.svc.GetStatus(c.Request.Context(), id)
	if statusErr != nil {
		err = statusErr
		c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
		return
	}

	// Success - err remains nil
	c.JSON(http.StatusOK, gin.H{"status": status})
}
