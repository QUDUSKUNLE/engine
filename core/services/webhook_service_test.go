package services

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/diagnoxix/core/ports"
	"github.com/diagnoxix/core/utils"
	"github.com/google/uuid"
)

type webhookServiceStub struct {
	verifyToken       string
	signatureValid    bool
	providerMessage   string
	receiveErr        error
	sendErr           error
	healthErr         error
	sentTo            string
	sentMessage       string
	interactiveReply  ports.WhatsAppInteractiveReply
	interactiveSentTo string
}

func (stub *webhookServiceStub) SendMessage(to, message string) error {
	stub.sentTo, stub.sentMessage = to, message
	return stub.sendErr
}
func (stub *webhookServiceStub) SendInteractiveReply(to string, reply ports.WhatsAppInteractiveReply) error {
	stub.interactiveSentTo, stub.interactiveReply = to, reply
	return stub.sendErr
}
func (stub *webhookServiceStub) MetaVerification(token string) bool { return token == stub.verifyToken }
func (stub *webhookServiceStub) ReceiveMessage([]byte) (string, error) {
	return stub.providerMessage, stub.receiveErr
}
func (stub *webhookServiceStub) IntegrationHealth() error { return stub.healthErr }
func (stub *webhookServiceStub) VerifyToken() string      { return stub.verifyToken }
func (stub *webhookServiceStub) VerifySignature([]byte, string) bool {
	return stub.signatureValid
}

type whatsappInboundRepositoryStub struct {
	inboxID    uuid.UUID
	duplicate  bool
	persistErr error
	persisted  int
	processed  int
}

func (stub *whatsappInboundRepositoryStub) PersistInbound(_ context.Context, _ []byte, _ string) (uuid.UUID, bool, error) {
	stub.persisted++
	return stub.inboxID, stub.duplicate, stub.persistErr
}
func (stub *whatsappInboundRepositoryStub) ProcessInbound(context.Context, uuid.UUID) error {
	stub.processed++
	return nil
}

func TestMetaVerification(t *testing.T) {
	service := &ServicesHandler{webhookService: &webhookServiceStub{verifyToken: "verify-me"}}
	tests := []struct {
		name       string
		target     string
		wantStatus int
		wantBody   string
	}{
		{"valid", "/?hub.mode=subscribe&hub.verify_token=verify-me&hub.challenge=challenge-1", http.StatusOK, "challenge-1"},
		{"wrong mode", "/?hub.mode=not-subscribe&hub.verify_token=verify-me&hub.challenge=challenge-1", http.StatusForbidden, ""},
		{"wrong token", "/?hub.mode=subscribe&hub.verify_token=wrong&hub.challenge=challenge-1", http.StatusForbidden, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, recorder := newServiceTestContext(http.MethodGet, tt.target, "")
			if err := service.MetaVerification(ctx); err != nil {
				t.Fatalf("MetaVerification() error = %v", err)
			}
			if recorder.Code != tt.wantStatus || recorder.Body.String() != tt.wantBody {
				t.Fatalf("response = %d %q, want %d %q", recorder.Code, recorder.Body.String(), tt.wantStatus, tt.wantBody)
			}
		})
	}
}

func TestSendWhatsAppMessage(t *testing.T) {
	stub := &webhookServiceStub{}
	service := &ServicesHandler{webhookService: stub}
	tests := []struct {
		name       string
		body       string
		sendErr    error
		wantStatus int
	}{
		{"malformed body", `{`, nil, http.StatusBadRequest},
		{"missing destination", `{"message":"hello"}`, nil, http.StatusBadRequest},
		{"missing message", `{"phone_number":"+123"}`, nil, http.StatusBadRequest},
		{"aliases", `{"to":"+123","text":"hello"}`, nil, http.StatusOK},
		{"provider failure", `{"phone_number":"+123","message":"hello"}`, errors.New("provider unavailable"), http.StatusBadGateway},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub.sendErr = tt.sendErr
			ctx, recorder := newServiceTestContext(http.MethodPost, "/", tt.body)
			if err := service.SendWhatsAppMessage(ctx); err != nil {
				t.Fatalf("SendWhatsAppMessage() error = %v", err)
			}
			if recorder.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}
			if tt.name == "aliases" && (stub.sentTo != "+123" || stub.sentMessage != "hello") {
				t.Fatalf("sent to %q message %q", stub.sentTo, stub.sentMessage)
			}
		})
	}

	stub.sendErr = nil
	ctx, recorder := newServiceTestContext(http.MethodPost, "/", `{"to":"+456","interactive":{"header":"Hi","body":"Choose","footer":"Footer","buttons":[{"id":"ok","title":"OK"}]}}`)
	if err := service.SendWhatsAppMessage(ctx); err != nil {
		t.Fatalf("SendWhatsAppMessage(interactive) error = %v", err)
	}
	if recorder.Code != http.StatusOK || stub.interactiveSentTo != "+456" ||
		stub.interactiveReply.Body != "Choose" || len(stub.interactiveReply.Buttons) != 1 {
		t.Fatalf("interactive reply status=%d, to=%q reply=%#v", recorder.Code, stub.interactiveSentTo, stub.interactiveReply)
	}
}

func TestWhatsAppIntegrationHealth(t *testing.T) {
	service := &ServicesHandler{webhookService: &webhookServiceStub{}}
	ctx, recorder := newServiceTestContext(http.MethodGet, "/", "")
	if err := service.WhatsAppIntegrationHealth(ctx); err != nil {
		t.Fatalf("WhatsAppIntegrationHealth() error = %v", err)
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("healthy status = %d, want %d", recorder.Code, http.StatusOK)
	}

	service.webhookService = &webhookServiceStub{healthErr: errors.New("not configured")}
	ctx, recorder = newServiceTestContext(http.MethodGet, "/", "")
	if err := service.WhatsAppIntegrationHealth(ctx); err != nil {
		t.Fatalf("WhatsAppIntegrationHealth(unhealthy) error = %v", err)
	}
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("unhealthy status = %d, want %d", recorder.Code, http.StatusServiceUnavailable)
	}
}

func TestReceiveWhatsAppMessageValidationAndDuplicate(t *testing.T) {
	payload := `{"entry":[]}`
	webhookStub := &webhookServiceStub{}
	service := &ServicesHandler{webhookService: webhookStub}

	webhookStub.signatureValid = false
	ctx, recorder := newServiceTestContext(http.MethodPost, "/", payload)
	if err := service.ReceiveWhatsAppMessage(ctx); err != nil {
		t.Fatalf("ReceiveWhatsAppMessage(bad signature) error = %v", err)
	}
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("bad signature status = %d, want %d", recorder.Code, http.StatusForbidden)
	}

	webhookStub.signatureValid = true
	webhookStub.receiveErr = errors.New("invalid payload")
	ctx, recorder = newServiceTestContext(http.MethodPost, "/", payload)
	if err := service.ReceiveWhatsAppMessage(ctx); err != nil {
		t.Fatalf("ReceiveWhatsAppMessage(invalid payload) error = %v", err)
	}
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("invalid payload status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}

	webhookStub.receiveErr = nil
	ctx, recorder = newServiceTestContext(http.MethodPost, "/", payload)
	if err := service.ReceiveWhatsAppMessage(ctx); err != nil {
		t.Fatalf("ReceiveWhatsAppMessage(no repository) error = %v", err)
	}
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("no repository status = %d, want %d", recorder.Code, http.StatusServiceUnavailable)
	}

	inbound := &whatsappInboundRepositoryStub{duplicate: true}
	service.whatsappInboundRepo = inbound
	ctx, recorder = newServiceTestContext(http.MethodPost, "/", payload)
	if err := service.ReceiveWhatsAppMessage(ctx); err != nil {
		t.Fatalf("ReceiveWhatsAppMessage(duplicate) error = %v", err)
	}
	if recorder.Code != http.StatusOK || inbound.persisted != 1 || inbound.processed != 0 {
		t.Fatalf("duplicate response=%d persisted=%d processed=%d", recorder.Code, inbound.persisted, inbound.processed)
	}

	inbound.persistErr = utils.ErrDatabaseError
	ctx, recorder = newServiceTestContext(http.MethodPost, "/", payload)
	if err := service.ReceiveWhatsAppMessage(ctx); err != nil {
		t.Fatalf("ReceiveWhatsAppMessage(persist failure) error = %v", err)
	}
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("persist failure status = %d, want %d", recorder.Code, http.StatusServiceUnavailable)
	}
}
