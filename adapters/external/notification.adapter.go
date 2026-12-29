package ex

import (
	"github.com/diagnoxix/adapters/external/templates/emails"
)

type NotificationAdapter struct {
	config        *EmailConfig
	emailTemplate emails.EmailTemplateHandler
}

func NewNotificationAdapter(config *EmailConfig) *NotificationAdapter {
	return &NotificationAdapter{
		config:        config,
		emailTemplate: *emails.NewEmailTemplateHandler(),
	}
}
