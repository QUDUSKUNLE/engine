package ai

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestInterpretLabResultRequestAndResponse(t *testing.T) {
	originalTransport := http.DefaultTransport
	t.Cleanup(func() {
		http.DefaultTransport = originalTransport
	})

	var requestBody string
	var requestURL string
	var contentType string
	http.DefaultTransport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		requestURL = req.URL.String()
		contentType = req.Header.Get("Content-Type")
		body, err := io.ReadAll(req.Body)
		if err != nil {
			t.Fatalf("read request body: %v", err)
		}
		requestBody = string(body)
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body: io.NopCloser(strings.NewReader(
				`{"choices":[{"message":{"role":"assistant","content":"Normal"}}]}`,
			)),
			Request: req,
		}, nil
	})

	adaptor := NewAIAdaptor("test-key")
	result, err := adaptor.InterpretLabResult("Hemoglobin: 14 g/dL")
	if err != nil {
		t.Fatalf("InterpretLabResult() error = %v", err)
	}

	if requestURL != "https://api.openai.com/v1/chat/completions" {
		t.Errorf("request URL = %q", requestURL)
	}
	if contentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", contentType)
	}
	for _, want := range []string{`"model":"gpt-4.1-2025-04-14"`, `"role":"system"`, `"role":"user"`, "Hemoglobin: 14 g/dL"} {
		if !strings.Contains(requestBody, want) {
			t.Errorf("request body %q does not contain %q", requestBody, want)
		}
	}

	response, ok := result.(ChatResponse)
	if !ok {
		t.Fatalf("InterpretLabResult() result type = %T, want ai.ChatResponse", result)
	}
	if len(response.Choices) != 1 {
		t.Fatalf("choices length = %d, want 1", len(response.Choices))
	}
	if got := response.Choices[0].Message.Content; got != "Normal" {
		t.Errorf("response content = %q, want %q", got, "Normal")
	}
}

func TestInterpretLabResultInvalidResponse(t *testing.T) {
	originalTransport := http.DefaultTransport
	t.Cleanup(func() {
		http.DefaultTransport = originalTransport
	})
	http.DefaultTransport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader("not-json")),
			Request:    req,
		}, nil
	})

	if _, err := NewAIAdaptor("test-key").InterpretLabResult("test"); err == nil {
		t.Error("InterpretLabResult() error = nil, want invalid JSON error")
	}
}
