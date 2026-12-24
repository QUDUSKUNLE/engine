package webhook

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/diagnoxix/core/ports"
)

type (
	WhatsappConfig struct {
		APIKey        string
		BaseURL       string
		VerifyToken   string
		AppSecret     string
		PhoneNumberID string
		GraphVersion  string
	}
	WhatsappAdapter struct {
		config *WhatsappConfig
		client *http.Client
	}
)

func NewWhatsappAdapter(config *WhatsappConfig) *WhatsappAdapter {
	return &WhatsappAdapter{
		config: config,
		client: &http.Client{Timeout: 15 * time.Second},
	}
}

func (adapter *WhatsappAdapter) SendMessage(phoneNumber, message string) error {
	if adapter.config == nil || adapter.config.APIKey == "" || adapter.config.PhoneNumberID == "" {
		return fmt.Errorf("WhatsApp is not configured")
	}

	payload := map[string]interface{}{
		"messaging_product": "whatsapp",
		"to":                phoneNumber,
		"text":              map[string]string{"body": message},
	}
	return adapter.send(payload)
}

func (adapter *WhatsappAdapter) SendInteractiveReply(phoneNumber string, reply ports.WhatsAppInteractiveReply) error {
	if adapter.config == nil || adapter.config.APIKey == "" || adapter.config.PhoneNumberID == "" {
		return fmt.Errorf("WhatsApp is not configured")
	}
	if strings.TrimSpace(reply.Body) == "" {
		return fmt.Errorf("interactive reply body is required")
	}
	if len(reply.Buttons) < 1 || len(reply.Buttons) > 3 {
		return fmt.Errorf("interactive replies require between 1 and 3 buttons")
	}

	buttons := make([]map[string]interface{}, 0, len(reply.Buttons))
	for _, button := range reply.Buttons {
		if strings.TrimSpace(button.ID) == "" || strings.TrimSpace(button.Title) == "" {
			return fmt.Errorf("interactive button id and title are required")
		}
		buttons = append(buttons, map[string]interface{}{
			"type": "reply",
			"reply": map[string]string{
				"id":    button.ID,
				"title": button.Title,
			},
		})
	}

	interactive := map[string]interface{}{
		"type": "button",
		"body": map[string]string{"text": reply.Body},
		"action": map[string]interface{}{
			"buttons": buttons,
		},
	}
	if strings.TrimSpace(reply.Header) != "" {
		interactive["header"] = map[string]string{"type": "text", "text": reply.Header}
	}
	if strings.TrimSpace(reply.Footer) != "" {
		interactive["footer"] = map[string]string{"text": reply.Footer}
	}

	return adapter.send(map[string]interface{}{
		"messaging_product": "whatsapp",
		"to":                phoneNumber,
		"type":              "interactive",
		"interactive":       interactive,
	})
}

func (adapter *WhatsappAdapter) send(payload map[string]interface{}) error {
	baseURL := adapter.config.BaseURL
	if baseURL == "" {
		baseURL = "https://graph.facebook.com"
	}
	version := adapter.config.GraphVersion
	if version == "" {
		version = "v22.0"
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("%s/%s/%s/messages", strings.TrimRight(baseURL, "/"), version, adapter.config.PhoneNumberID)
	request, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", "Bearer "+adapter.config.APIKey)
	request.Header.Set("Content-Type", "application/json")

	response, err := adapter.client.Do(request)
	if err != nil {
		var networkError net.Error
		if strings.Contains(err.Error(), "Client.Timeout") || (errors.As(err, &networkError) && networkError.Timeout()) {
			log.Printf("WhatsApp Graph API request timed out")
			return fmt.Errorf("WhatsApp API request timed out")
		}
		log.Printf("WhatsApp Graph API network request failed")
		return fmt.Errorf("WhatsApp API request failed")
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		responseBody, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		var providerError struct {
			Error struct {
				Code int `json:"code"`
			} `json:"error"`
		}
		_ = json.Unmarshal(responseBody, &providerError)
		log.Printf("WhatsApp Graph API request failed status=%d provider_code=%d", response.StatusCode, providerError.Error.Code)
		if providerError.Error.Code != 0 {
			return fmt.Errorf("WhatsApp API request failed (status %d, provider code %d)", response.StatusCode, providerError.Error.Code)
		}
		return fmt.Errorf("WhatsApp API request failed (status %d)", response.StatusCode)
	}
	return nil
}

func (adapter *WhatsappAdapter) ReceiveMessage(payload []byte) (string, error) {
	var webhook struct {
		Entry []struct {
			Changes []struct {
				Value struct {
					Messages []struct {
						ID   string `json:"id"`
						From string `json:"from"`
						Text struct {
							Body string `json:"body"`
						} `json:"text"`
					} `json:"messages"`
				} `json:"value"`
			} `json:"changes"`
		} `json:"entry"`
	}
	if err := json.Unmarshal(payload, &webhook); err != nil {
		return "", fmt.Errorf("invalid WhatsApp webhook payload: %w", err)
	}
	for _, entry := range webhook.Entry {
		for _, change := range entry.Changes {
			if len(change.Value.Messages) > 0 {
				message := change.Value.Messages[0]
				return message.ID, nil
			}
		}
	}
	return "", nil
}

func (adapter *WhatsappAdapter) MetaVerification(token string) bool {
	return adapter.config != nil && adapter.config.VerifyToken != "" && token == adapter.config.VerifyToken
}

func (adapter *WhatsappAdapter) IntegrationHealth() error {
	if adapter.config == nil || adapter.config.APIKey == "" || adapter.config.PhoneNumberID == "" {
		return fmt.Errorf("WhatsApp is not configured")
	}
	return nil
}

func (adapter *WhatsappAdapter) VerifyToken() string {
	if adapter.config == nil {
		return ""
	}
	return adapter.config.VerifyToken
}

func (adapter *WhatsappAdapter) VerifySignature(payload []byte, signature string) bool {
	if adapter.config == nil || adapter.config.AppSecret == "" {
		return false
	}
	const prefix = "sha256="
	if !strings.HasPrefix(signature, prefix) {
		return false
	}
	mac := hmac.New(sha256.New, []byte(adapter.config.AppSecret))
	_, _ = mac.Write(payload)
	expected, err := hex.DecodeString(strings.TrimPrefix(signature, prefix))
	return err == nil && hmac.Equal(mac.Sum(nil), expected)
}
