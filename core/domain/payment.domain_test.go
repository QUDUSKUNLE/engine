package domain

import (
	"testing"
	"time"

	"github.com/diagnoxix/adapters/db"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

func TestCreatePaymentDTOValidation(t *testing.T) {
	validate := validator.New()
	valid := CreatePaymentDTO{
		AppointmentID: uuid.NewString(), Amount: 100, Currency: "NGN",
		PaymentMethod: db.PaymentMethod(PaymentMethodCard),
		PaymentProvider: string(PaymentProviderPaystack),
	}
	if err := validate.Struct(valid); err != nil {
		t.Fatalf("valid payment failed validation: %v", err)
	}

	tests := []struct {
		name string
		edit func(*CreatePaymentDTO)
	}{
		{name: "invalid appointment ID", edit: func(dto *CreatePaymentDTO) { dto.AppointmentID = "bad-id" }},
		{name: "nonpositive amount", edit: func(dto *CreatePaymentDTO) { dto.Amount = 0 }},
		{name: "currency length", edit: func(dto *CreatePaymentDTO) { dto.Currency = "US" }},
		{name: "invalid method", edit: func(dto *CreatePaymentDTO) { dto.PaymentMethod = "cheque" }},
		{name: "invalid provider", edit: func(dto *CreatePaymentDTO) { dto.PaymentProvider = "UNKNOWN" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dto := valid
			tt.edit(&dto)
			if err := validate.Struct(dto); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestPaymentRequestValidation(t *testing.T) {
	validate := validator.New()
	paymentID := uuid.NewString()

	if err := validate.Struct(GetPaymentDTO{PaymentID: paymentID}); err != nil {
		t.Fatalf("valid get payment request failed validation: %v", err)
	}
	if err := validate.Struct(RefundPaymentDTO{
		PaymentID: paymentID, RefundAmount: 10, RefundReason: "Duplicate payment",
	}); err != nil {
		t.Fatalf("valid refund request failed validation: %v", err)
	}
	if err := validate.Struct(PaymentWebhookDTO{
		PaymentID: paymentID, Status: db.PaymentStatus("success"), TransactionID: "tx-1",
	}); err != nil {
		t.Fatalf("valid webhook failed validation: %v", err)
	}
	if err := validate.Struct(VerifyPaymentDTO{Reference: "payment-ref"}); err != nil {
		t.Fatalf("valid verification request failed validation: %v", err)
	}

	if err := validate.Struct(RefundPaymentDTO{PaymentID: paymentID, RefundAmount: 0}); err == nil {
		t.Fatal("expected invalid refund amount and missing reason to fail validation")
	}
	if err := validate.Struct(PaymentWebhookDTO{PaymentID: paymentID, Status: "unknown", TransactionID: "tx-1"}); err == nil {
		t.Fatal("expected invalid webhook status to fail validation")
	}
	if err := validate.Struct(VerifyPaymentDTO{}); err == nil {
		t.Fatal("expected missing verification reference to fail validation")
	}
}

func TestListPaymentsDTOValidation(t *testing.T) {
	validate := validator.New()
	from := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(24 * time.Hour)
	valid := ListPaymentsDTO{
		DiagnosticCentreID: uuid.NewString(), PatientID: uuid.NewString(),
		Status: db.PaymentStatus("success"), FromDate: from, ToDate: to,
	}
	if err := validate.Struct(valid); err != nil {
		t.Fatalf("valid payment query failed validation: %v", err)
	}

	valid.ToDate = from.Add(-time.Hour)
	if err := validate.Struct(valid); err == nil {
		t.Fatal("expected end date before start date to fail validation")
	}
	valid.ToDate = to
	valid.Status = "unknown"
	if err := validate.Struct(valid); err == nil {
		t.Fatal("expected invalid status to fail validation")
	}
}
