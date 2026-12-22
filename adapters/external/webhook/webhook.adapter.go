package webhook

type (
	WhatsappConfig struct {
		APIKey      string
		BaseURL     string
		VerifyToken string
	}
	WhatsappAdapter struct {
		config *WhatsappConfig
	}
)

func NewWhatsappAdapter(config *WhatsappConfig) *WhatsappAdapter {
	return &WhatsappAdapter{
		config: config,
	}
}

func (adapter *WhatsappAdapter) SendMessage(phoneNumber, message string) error {
	return nil
}

func (adapter *WhatsappAdapter) ReceiveMessage() (string, error) {
	return "", nil
}

func (adapter *WhatsappAdapter) MetaVerification(token string) bool {
	return adapter.config != nil && token == adapter.config.APIKey
}

func (adapter *WhatsappAdapter) IntegrationHealth() error {
	return nil
}

func (adapter *WhatsappAdapter) VerifyToken() string {
	return adapter.config.VerifyToken
}
