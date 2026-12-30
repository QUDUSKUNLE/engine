package ex

import (
	"bufio"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"testing"

	"github.com/diagnoxix/adapters/external/templates/emails"
)

func TestNewEmailConfig(t *testing.T) {
	testPassword := strings.Repeat("m", 12)
	input := EmailConfig{
		Host: "smtp.example.com", Port: 587, Username: "user",
		Password: testPassword, From: "from@example.com", EmailType: GMAIL,
	}

	got := NewEmailConfig(input)

	if got == &input {
		t.Fatal("NewEmailConfig returned the input pointer")
	}
	if *got != input {
		t.Fatalf("NewEmailConfig() = %#v, want %#v", *got, input)
	}
}

func TestNotificationAdapterAuth(t *testing.T) {
	testPassword := strings.Repeat("m", 12)
	adapter := &NotificationAdapter{config: &EmailConfig{
		Host: "127.0.0.1", Username: "user", Password: testPassword,
	}}

	protocol, initial, err := adapter.auth().Start(&smtp.ServerInfo{Name: "127.0.0.1"})
	if err != nil {
		t.Fatalf("auth.Start() error = %v", err)
	}
	if protocol != "PLAIN" {
		t.Fatalf("auth protocol = %q, want PLAIN", protocol)
	}
	if got := string(initial); got != "\x00user\x00"+testPassword {
		t.Fatalf("auth response = %q, want PLAIN credentials", got)
	}
}

func TestSendEmailTemplateError(t *testing.T) {
	adapter := NewNotificationAdapter(&EmailConfig{})

	err := adapter.SendEmail("to@example.com", "Subject", "unknown", nil)
	if err == nil || !strings.Contains(err.Error(), "failed to execute template") {
		t.Fatalf("SendEmail() error = %v, want template execution error", err)
	}
}

func TestSendEmail(t *testing.T) {
	testPassword := strings.Repeat("m", 12)
	for _, emailType := range []EmailType{GMAIL, ZOHO} {
		t.Run(string(emailType), func(t *testing.T) {
			address, messages, serverErrors, closeServer := startSMTPServer(t)
			defer closeServer()

			host, port := splitAddress(t, address)
			adapter := NewNotificationAdapter(&EmailConfig{
				Host: host, Port: port, Username: "user", Password: testPassword,
				From: "from@example.com", EmailType: emailType,
			})
			data := &emails.EmailVerificationData{
				Name: "Ada", VerificationLink: "https://example.com/verify",
				ExpiryDuration: "24 hours",
			}

			if err := adapter.SendEmail("to@example.com", "Verify account", emails.TemplateEmailVerification, data); err != nil {
				t.Fatalf("SendEmail() error = %v", err)
			}

			select {
			case message := <-messages:
				for _, want := range []string{
					"From: DiagnoxixAI <from@example.com>",
					"To: to@example.com",
					"Subject: Verify account",
					"Content-Type: text/html; charset=utf-8",
					"https://example.com/verify",
				} {
					if !strings.Contains(message, want) {
						t.Errorf("email message does not contain %q\n%s", want, message)
					}
				}
			case err := <-serverErrors:
				t.Fatalf("SMTP server error = %v", err)
			}
		})
	}
}

func TestSendSMS(t *testing.T) {
	adapter := &NotificationAdapter{}
	if err := adapter.SendSMS("+123456789", "hello"); err != nil {
		t.Fatalf("SendSMS() error = %v", err)
	}
}

func startSMTPServer(t *testing.T) (address string, messages <-chan string, serverErrors <-chan error, closeServer func()) {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen() error = %v", err)
	}
	messageCh := make(chan string, 1)
	errorCh := make(chan error, 1)

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			errorCh <- err
			return
		}
		defer conn.Close()

		reader := bufio.NewReader(conn)
		writer := bufio.NewWriter(conn)
		write := func(response string) error {
			if _, err := writer.WriteString(response); err != nil {
				return err
			}
			return writer.Flush()
		}
		if err := write("220 localhost ESMTP\r\n"); err != nil {
			errorCh <- err
			return
		}

		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				errorCh <- err
				return
			}
			switch {
			case strings.HasPrefix(line, "EHLO "), strings.HasPrefix(line, "HELO "):
				if err := write("250-localhost\r\n250 AUTH PLAIN\r\n"); err != nil {
					errorCh <- err
					return
				}
			case strings.HasPrefix(line, "AUTH PLAIN"):
				if err := write("235 2.7.0 Authentication successful\r\n"); err != nil {
					errorCh <- err
					return
				}
			case strings.HasPrefix(line, "MAIL FROM:"), strings.HasPrefix(line, "RCPT TO:"):
				if err := write("250 OK\r\n"); err != nil {
					errorCh <- err
					return
				}
			case line == "DATA\r\n":
				if err := write("354 End data with <CR><LF>.<CR><LF>\r\n"); err != nil {
					errorCh <- err
					return
				}
				var data strings.Builder
				for {
					line, err := reader.ReadString('\n')
					if err != nil {
						errorCh <- err
						return
					}
					if line == ".\r\n" {
						break
					}
					data.WriteString(line)
				}
				messageCh <- data.String()
				if err := write("250 OK\r\n"); err != nil {
					errorCh <- err
					return
				}
			case strings.HasPrefix(line, "QUIT"):
				_ = write("221 Bye\r\n")
				return
			default:
				if err := write("250 OK\r\n"); err != nil {
					errorCh <- err
					return
				}
			}
		}
	}()

	return listener.Addr().String(), messageCh, errorCh, func() { _ = listener.Close() }
}

func splitAddress(t *testing.T, address string) (string, int) {
	t.Helper()
	host, portText, err := net.SplitHostPort(address)
	if err != nil {
		t.Fatalf("net.SplitHostPort(%q) error = %v", address, err)
	}
	var port int
	if _, err := fmt.Sscanf(portText, "%d", &port); err != nil {
		t.Fatalf("parse port %q: %v", portText, err)
	}
	return host, port
}
