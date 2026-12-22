package ports

type WebhookService interface {
	SendMessage(phoneNumber, message string) error
	MetaVerification(token string) bool
	ReceiveMessage() (string, error)
	IntegrationHealth() error
	VerifyToken() string
}
