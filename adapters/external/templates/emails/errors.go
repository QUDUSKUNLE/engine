package emails

import (
	"fmt"
)

// TemplateError represents an error that occurred during template rendering
type TemplateError struct {
	Template string
	Err      error
}

func (e *TemplateError) Error() string {
	return fmt.Sprintf("template error in %s: %v", e.Template, e.Err)
}

// ValidationError represents an error in template data validation
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error: %s - %s", e.Field, e.Message)
}

// NewTemplateError creates a new template error
func NewTemplateError(template string, err error) error {
	return &TemplateError{
		Template: template,
		Err:      err,
	}
}

// NewValidationError creates a new validation error
func NewValidationError(field, message string) error {
	return &ValidationError{
		Field:   field,
		Message: message,
	}
}

// ValidateTemplateData validates the required fields in template data
func ValidateTemplateData(data interface{}) error {
	switch v := data.(type) {
	case *EmailVerificationData:
		return validateEmailVerificationData(v)
	case *AppointmentData:
		return validateAppointmentData(v)
	case *PaymentData:
		return validatePaymentData(v)
	}
	return nil
}

func validateEmailVerificationData(data *EmailVerificationData) error {
	if data == nil {
		return NewValidationError("EmailVerificationData", "data cannot be nil")
	}
	if data.Name == "" {
		return NewValidationError("Name", "cannot be empty")
	}
	if data.VerificationLink == "" {
		return NewValidationError("VerificationLink", "cannot be empty")
	}
	if data.ExpiryDuration == "" {
		return NewValidationError("ExpiryDuration", "cannot be empty")
	}
	return nil
}

func validateAppointmentData(data *AppointmentData) error {
	if data == nil {
		return NewValidationError("AppointmentData", "data cannot be nil")
	}
	if data.PatientName == "" {
		return NewValidationError("PatientName", "cannot be empty")
	}
	if data.AppointmentID == "" {
		return NewValidationError("AppointmentID", "cannot be empty")
	}
	if data.AppointmentDate.IsZero() {
		return NewValidationError("AppointmentDate", "cannot be zero")
	}
	return nil
}

func validatePaymentData(data *PaymentData) error {
	if data == nil {
		return NewValidationError("PaymentData", "data cannot be nil")
	}
	if data.TransactionID == "" {
		return NewValidationError("TransactionID", "cannot be empty")
	}
	if data.PaymentAmount <= 0 {
		return NewValidationError("StaffNotificationData", "data cannot be nil")
	}
	if data.PatientName == "" {
		return NewValidationError("PatientName", "cannot be empty")
	}
	return nil
}
