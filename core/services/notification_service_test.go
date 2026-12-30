package services

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/diagnoxix/adapters/db"
	"github.com/diagnoxix/core/domain"
	"github.com/diagnoxix/core/ports"
	"github.com/diagnoxix/core/services/websocket"
	"github.com/diagnoxix/core/utils"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type notificationServiceStub struct {
	err      error
	emailTo  string
	subject  string
	template string
	data     interface{}
}

func (stub *notificationServiceStub) SendEmail(to, subject, template string, data interface{}) error {
	stub.emailTo, stub.subject, stub.template, stub.data = to, subject, template, data
	return stub.err
}
func (stub *notificationServiceStub) SendSMS(string, string) error { return stub.err }

func TestEmailServiceDelegatesEmail(t *testing.T) {
	stub := &notificationServiceStub{err: errors.New("mail offline")}
	service := &ServicesHandler{notificationPort: stub}
	data := map[string]string{"name": "Ada"}

	service.EmailService(data, "ada@example.com", "Welcome", "welcome")
	if stub.emailTo != "ada@example.com" || stub.subject != "Welcome" ||
		stub.template != "welcome" || stub.data.(map[string]string)["name"] != "Ada" {
		t.Fatalf("email service call = %#v", stub)
	}
}

func TestNotificationHandlersRejectMissingAuthentication(t *testing.T) {
	service := &ServicesHandler{}
	tests := []struct {
		name    string
		handler func(echo.Context) error
	}{
		{"get notifications", service.GetNotifications},
		{"mark read", service.MarkNotificationRead},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, recorder := newServiceTestContext(http.MethodGet, "/", "")
			err := tt.handler(ctx)
			if recorder.Code != http.StatusUnauthorized {
				if httpErr, ok := err.(*echo.HTTPError); !ok || httpErr.Code != http.StatusUnauthorized {
					t.Fatalf("status = %d, handler error = %v; want unauthorized", recorder.Code, err)
				}
			}
		})
	}
}

func TestNotificationConvenienceMethodsAcceptRequests(t *testing.T) {
	service := &ServicesHandler{WebSocketManager: websocket.NewWebSocketManager()}
	userID, appointmentID := uuid.New(), uuid.New()
	tests := []struct {
		name string
		call func() error
	}{
		{"create and send", func() error {
			return service.CreateAndSendNotification(context.Background(), userID, domain.AppointmentCreated, "Title", "Message", nil)
		}},
		{"appointment", func() error {
			return service.SendAppointmentNotification(context.Background(), userID, appointmentID, domain.AppointmentConfirmed, "")
		}},
		{"appointment custom message", func() error {
			return service.SendAppointmentNotification(context.Background(), userID, appointmentID, "OTHER", "Custom")
		}},
		{"lab result normal", func() error {
			return service.SendLabResultNotification(context.Background(), userID, "CBC", false)
		}},
		{"lab result abnormal", func() error {
			return service.SendLabResultNotification(context.Background(), userID, "CBC", true)
		}},
		{"AI analysis", func() error {
			return service.SendAIAnalysisNotification(context.Background(), userID, "CBC", "analysis-1")
		}},
		{"system", func() error {
			return service.SendSystemNotification(context.Background(), userID, "System", "Message")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); err != nil {
				t.Fatalf("notification method error = %v", err)
			}
		})
	}
	service.BroadcastToAllUsers("title", "message", map[string]interface{}{"key": "value"})
}

var _ ports.NotificationService = (*notificationServiceStub)(nil)
var _ ports.NotificationRepository = (*notificationRepositoryStub)(nil)

type notificationRepositoryStub struct{}

func (*notificationRepositoryStub) CreateNotification(context.Context, db.CreateNotificationParams) (*db.Notification, error) {
	return nil, nil
}
func (*notificationRepositoryStub) GetNotifications(context.Context, db.GetUserNotificationsParams) ([]*db.Notification, error) {
	return nil, nil
}
func (*notificationRepositoryStub) MarkNotificationRead(context.Context, db.MarkAsReadParams) (*db.Notification, error) {
	return nil, nil
}
func (*notificationRepositoryStub) MarkNotificationReadAll(context.Context, string) error { return nil }

func TestNotificationRepositoryFailureResponse(t *testing.T) {
	service := &ServicesHandler{notificationRepo: &notificationRepositoryStub{}}
	ctx, _ := newServiceTestContext(http.MethodGet, "/", "")
	setServiceTestUser(ctx, string(db.UserEnumPATIENT))
	ctx.Set(utils.ValidatedQueryParamDTO, &domain.GetNotificationsDTO{})
	if err := service.GetNotifications(ctx); err != nil {
		t.Fatalf("GetNotifications() error = %v", err)
	}
}
