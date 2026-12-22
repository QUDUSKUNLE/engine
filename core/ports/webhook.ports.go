package ports

type WebhookService interface {
	SendMessage(phoneNumber, message string) error
	MetaVerification(token string) bool
	ReceiveMessage(payload []byte) (string, error)
	IntegrationHealth() error
	VerifyToken() string
	VerifySignature(payload []byte, signature string) bool
}
