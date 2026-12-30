package websocket

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/diagnoxix/core/domain"
	"github.com/diagnoxix/core/utils"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

func TestMain(m *testing.M) {
	utils.Logger = zap.NewNop()
	utils.Sugar = utils.Logger.Sugar()
	os.Exit(m.Run())
}

func TestWebSocketManagerRegistrationAndUnregistration(t *testing.T) {
	manager := NewWebSocketManager()
	client := &Client{
		ID:       "client-1",
		UserID:   "user-1",
		Send:     make(chan *NotificationMessage, 1),
		Manager:  manager,
		LastSeen: time.Now(),
	}

	manager.registerClient(client)
	if !manager.IsUserConnected(client.UserID) || manager.GetConnectedClients() != 1 {
		t.Fatal("registered client is not reflected in manager state")
	}

	select {
	case welcome := <-client.Send:
		if welcome.Type != "connection_established" ||
			welcome.UserID != client.UserID ||
			welcome.Title != "Connected" ||
			welcome.Message != "Real-time notifications enabled" {
			t.Fatalf("welcome message = %#v", welcome)
		}
		if _, err := uuid.Parse(welcome.ID); err != nil {
			t.Fatalf("welcome message ID %q is not a UUID: %v", welcome.ID, err)
		}
		if welcome.Timestamp.IsZero() {
			t.Fatal("welcome message has no timestamp")
		}
	default:
		t.Fatal("registration did not queue a welcome message")
	}

	manager.unregisterClient(client)
	if manager.IsUserConnected(client.UserID) || manager.GetConnectedClients() != 0 {
		t.Fatal("unregistered client remains in manager state")
	}
	if _, ok := <-client.Send; ok {
		t.Fatal("unregistration did not close the client send channel")
	}
}

func TestWebSocketManagerBroadcastsOnlyToTargetUser(t *testing.T) {
	manager := NewWebSocketManager()
	target := &Client{UserID: "target", Send: make(chan *NotificationMessage, 1)}
	other := &Client{UserID: "other", Send: make(chan *NotificationMessage, 1)}
	manager.clients[target.UserID] = target
	manager.clients[other.UserID] = other

	message := &NotificationMessage{UserID: target.UserID, Type: "test"}
	manager.broadcastMessage(message)

	select {
	case got := <-target.Send:
		if got != message {
			t.Fatalf("target received %#v, want the broadcast message", got)
		}
	default:
		t.Fatal("target did not receive broadcast")
	}
	select {
	case got := <-other.Send:
		t.Fatalf("non-target user received broadcast: %#v", got)
	default:
	}
}

func TestWebSocketManagerSendNotificationQueuesDomainFields(t *testing.T) {
	manager := NewWebSocketManager()
	manager.broadcast = make(chan *NotificationMessage, 1)
	userID := uuid.New()
	notificationID := uuid.New()
	createdAt := time.Date(2026, time.December, 30, 12, 0, 0, 0, time.UTC)
	notification := &domain.Notification{
		ID:        notificationID,
		UserID:    userID,
		Type:      domain.AppointmentCreated,
		Title:     "Appointment scheduled",
		Message:   "Your appointment is confirmed",
		CreatedAt: createdAt,
		Metadata:  map[string]interface{}{"appointment_id": "appt-1"},
	}
	manager.SendNotification(userID.String(), notification)
	got := <-manager.broadcast
	if got.Type != string(notification.Type) ||
		got.UserID != userID.String() ||
		got.Title != notification.Title ||
		got.Message != notification.Message ||
		got.ID != notificationID.String() ||
		!got.Timestamp.Equal(createdAt) ||
		got.Data["appointment_id"] != "appt-1" {
		t.Fatalf("broadcast notification = %#v", got)
	}
}

func TestWebSocketManagerSendCustomNotification(t *testing.T) {
	manager := NewWebSocketManager()
	manager.broadcast = make(chan *NotificationMessage, 1)
	data := map[string]interface{}{"source": "test"}

	manager.SendCustomNotification("user-1", "custom", "Title", "Message", data)
	got := <-manager.broadcast
	if got.Type != "custom" || got.UserID != "user-1" ||
		got.Title != "Title" || got.Message != "Message" || got.Data["source"] != "test" {
		t.Fatalf("custom notification = %#v", got)
	}
	if _, err := uuid.Parse(got.ID); err != nil {
		t.Fatalf("custom notification ID %q is not a UUID: %v", got.ID, err)
	}
	if time.Since(got.Timestamp) > time.Second {
		t.Fatalf("custom notification timestamp is stale: %v", got.Timestamp)
	}
}

func TestClientHandleMessage(t *testing.T) {
	client := &Client{UserID: "user-1", Send: make(chan *NotificationMessage, 1)}

	client.handleMessage([]byte(`{"type":"ping"}`))
	select {
	case response := <-client.Send:
		if response.Type != "pong" || response.UserID != client.UserID {
			t.Fatalf("ping response = %#v", response)
		}
		if _, err := uuid.Parse(response.ID); err != nil {
			t.Fatalf("pong ID %q is not a UUID: %v", response.ID, err)
		}
	default:
		t.Fatal("ping did not produce a pong")
	}

	for _, message := range []string{
		`not-json`,
		`{"type":3}`,
		`{"type":"unknown"}`,
		`{"type":"mark_read","notification_id":"notification-1"}`,
	} {
		client.handleMessage([]byte(message))
	}
	select {
	case response := <-client.Send:
		t.Fatalf("unexpected response to non-ping message: %#v", response)
	default:
	}
}

func TestWebSocketManagerEvictsStaleClient(t *testing.T) {
	manager := NewWebSocketManager()
	client := &Client{
		UserID:   "user-1",
		Send:     make(chan *NotificationMessage, 1),
		LastSeen: time.Now().Add(-time.Minute),
	}
	manager.clients[client.UserID] = client

	manager.pingClients()

	if manager.IsUserConnected(client.UserID) {
		t.Fatal("stale client remains connected")
	}
	if _, ok := <-client.Send; ok {
		t.Fatal("stale client send channel was not closed")
	}
}

func TestHandleWebSocketRequiresUserID(t *testing.T) {
	manager := NewWebSocketManager()
	e := echo.New()
	request := httptest.NewRequest(http.MethodGet, "/ws", nil)
	recorder := httptest.NewRecorder()

	err := manager.HandleWebSocket(e.NewContext(request, recorder))
	if err != nil {
		t.Fatalf("HandleWebSocket() error = %v", err)
	}
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
	if manager.GetConnectedClients() != 0 {
		t.Fatal("missing user_id request unexpectedly registered a client")
	}
}
