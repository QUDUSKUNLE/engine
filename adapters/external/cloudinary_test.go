package ex

import (
	"context"
	"testing"
	"time"
)

func TestExtractValue(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		pattern string
		want    string
	}{
		{name: "single capture", text: "Name: Ada Lovelace", pattern: `Name:\s*(.+)`, want: "Ada Lovelace"},
		{name: "trims whitespace", text: "Age= 32 ", pattern: `Age=\s*(\S+)`, want: "32"},
		{name: "no match", text: "unknown", pattern: `Name:\s*(.+)`, want: ""},
		{name: "no capture", text: "Ada", pattern: `Ada`, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ExtractValue(tt.text, tt.pattern); got != tt.want {
				t.Fatalf("ExtractValue() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCalculateEDD(t *testing.T) {
	scanDate := time.Date(2026, time.January, 10, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		ga   string
		want time.Time
	}{
		{name: "12 weeks 3 days", ga: "12w3d", want: scanDate.AddDate(0, 0, 193)},
		{name: "uppercase and whitespace", ga: "12W 3D", want: scanDate.AddDate(0, 0, 193)},
		{name: "40 weeks", ga: "40w0d", want: scanDate},
		{name: "invalid gestational age", ga: "invalid", want: scanDate},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CalculateEDD(scanDate, tt.ga); !got.Equal(tt.want) {
				t.Fatalf("CalculateEDD() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCloudinaryUploaderCanceledContext(t *testing.T) {
	t.Setenv("CLOUDINARY_CLOUD_NAME", "test-cloud")
	t.Setenv("CLOUDINARY_API_KEY", "test-key")
	t.Setenv("CLOUDINARY_API_SECRET", "test-secret")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	url, err := cloudinaryUploader(ctx, []byte("test"))
	if err == nil {
		t.Fatal("cloudinaryUploader() error = nil, want canceled context error")
	}
	if url != "" {
		t.Fatalf("cloudinaryUploader() URL = %q, want empty", url)
	}
}

func TestToInt(t *testing.T) {
	if got := toInt("42"); got != 42 {
		t.Fatalf("toInt(\"42\") = %d, want 42", got)
	}
	if got := toInt("invalid"); got != 0 {
		t.Fatalf("toInt(\"invalid\") = %d, want 0", got)
	}
}
