package ex

import (
	"strings"
	"testing"

	"github.com/diagnoxix/adapters/external/templates/emails"
)

func TestNewNotificationAdapter(t *testing.T) {
	testPassword := strings.Repeat("n", 12)
	config := &EmailConfig{
		Host: "smtp.example.com", Port: 587,
		Username: "user", Password: testPassword,
		From: "from@example.com", EmailType: GMAIL,
	}

	adapter := NewNotificationAdapter(config)

	if adapter == nil {
		t.Fatal("NewNotificationAdapter() = nil")
	}
	if adapter.config != config {
		t.Fatal("NewNotificationAdapter() did not retain the provided config")
	}
	if _, err := adapter.emailTemplate.ExecuteTemplate(emails.TemplateEmailVerification, &emails.EmailVerificationData{
		Name: "Ada", VerificationLink: "https://example.com/verify", ExpiryDuration: "24 hours",
	}); err != nil {
		t.Fatalf("email template handler cannot render verification template: %v", err)
	}
}

func TestNewNotificationAdapterNilConfig(t *testing.T) {
	adapter := NewNotificationAdapter(nil)

	if adapter == nil {
		t.Fatal("NewNotificationAdapter() = nil")
	}
	if adapter.config != nil {
		t.Fatalf("NewNotificationAdapter(nil).config = %#v, want nil", adapter.config)
	}
}
