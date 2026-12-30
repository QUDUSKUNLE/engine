package apichecksuite

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"os/signal"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestWebSocketConnection(t *testing.T) {
	// WebSocket server URL
	u := url.URL{Scheme: "ws", Host: "host:7556", Path: "/v1/ws/notifications"}
	q := u.Query()
	q.Set("user_id", "test-user-123")
	u.RawQuery = q.Encode()

	fmt.Printf("Connecting to %s\n", u.String())

	// Connect to WebSocket
	c := dialWebSocket(t, u.String())
	defer c.Close()

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)
	defer signal.Stop(interrupt)

	done := make(chan struct{})
	go readWebSocketMessages(c, done)

	fmt.Println("✅ Connected! Waiting for notifications...")
	fmt.Println("💡 You can now send test notifications from another terminal:")
	fmt.Println("   curl -X POST http://localhost:7556/v1/ws/test-notification \\")
	fmt.Println("     -H \"Content-Type: application/json\" \\")
	fmt.Println("     -d '{\"user_id\":\"test-user-123\",\"title\":\"Test\",\"message\":\"Hello WebSocket!\"}'")
	fmt.Println("\n🛑 Press Ctrl+C to exit")

	waitForWebSocket(c, done, interrupt)
}

func dialWebSocket(t *testing.T, address string) *websocket.Conn {
	t.Helper()
	conn, response, err := websocket.DefaultDialer.Dial(address, nil)
	if err != nil {
		if response != nil && response.Body != nil {
			if closeErr := response.Body.Close(); closeErr != nil {
				t.Errorf("Failed to close WebSocket response body: %v", closeErr)
			}
		}
		t.Fatalf("Failed to connect: %v", err)
	}
	if response != nil && response.Body != nil {
		t.Cleanup(func() {
			if err := response.Body.Close(); err != nil {
				t.Errorf("Failed to close WebSocket response body: %v", err)
			}
		})
	}
	return conn
}

func readWebSocketMessages(conn *websocket.Conn, done chan<- struct{}) {
	defer close(done)
	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			log.Println("Read error:", err)
			return
		}
		fmt.Printf("📬 Received: %s\n", message)
	}
}

func waitForWebSocket(conn *websocket.Conn, done <-chan struct{}, interrupt <-chan os.Signal) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"ping"}`))
			if err != nil {
				log.Println("Write error:", err)
				return
			}
		case <-interrupt:
			log.Println("Interrupt received, closing connection...")
			err := conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
			if err != nil {
				log.Println("Write close error:", err)
				return
			}

			select {
			case <-done:
			case <-time.After(time.Second):
			}
			return
		}
	}
}
