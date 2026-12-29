package emails

import (
	"bytes"
	"html/template"
	"testing"
	"time"
)

func TestTimeFormat(t *testing.T) {
	got := TimeFormat(time.Date(2026, time.January, 2, 13, 5, 0, 0, time.UTC))
	if got != "1:05 PM" {
		t.Fatalf("TimeFormat() = %q, want %q", got, "1:05 PM")
	}
}

func TestDateFormat(t *testing.T) {
	got := DateFormat(time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC))
	if got != "Friday, January 2, 2026" {
		t.Fatalf("DateFormat() = %q, want %q", got, "Friday, January 2, 2026")
	}
}

func TestFormatNaira(t *testing.T) {
	tests := []struct {
		amount float64
		want   string
	}{
		{amount: 1250, want: "₦1250.00"},
		{amount: 19.5, want: "₦19.50"},
		{amount: -2, want: "₦-2.00"},
	}

	for _, tt := range tests {
		if got := FormatNaira(tt.amount); got != tt.want {
			t.Errorf("FormatNaira(%v) = %q, want %q", tt.amount, got, tt.want)
		}
	}
}

func TestFormatTestType(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "BLOOD_TEST", want: "Blood Test"},
		{input: "x_ray", want: "X Ray"},
		{input: "cholesterol", want: "Cholesterol"},
	}

	for _, tt := range tests {
		if got := FormatTestType(tt.input); got != tt.want {
			t.Errorf("FormatTestType(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestTruncateString(t *testing.T) {
	tests := []struct {
		input  string
		length int
		want   string
	}{
		{input: "short", length: 10, want: "short"},
		{input: "abcdefgh", length: 6, want: "abc..."},
		{input: "abcdefgh", length: 3, want: "..."},
		{input: "abcdefgh", length: 2, want: ".."},
		{input: "abcdefgh", length: 0, want: ""},
	}

	for _, tt := range tests {
		if got := TruncateString(tt.input, tt.length); got != tt.want {
			t.Errorf("TruncateString(%q, %d) = %q, want %q", tt.input, tt.length, got, tt.want)
		}
	}
}

func TestAddTemplateFuncs(t *testing.T) {
	tmpl := AddTemplateFuncs(template.New("test"))
	tmpl, err := tmpl.Parse(`{{defaultString "" "fallback"}}|{{hasPrefix "diagnoxix" "diag"}}|{{formatTime (timeAdd (timeAdd . "1h") "-30m")}}`)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	base := time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC)
	var output bytes.Buffer
	if err := tmpl.Execute(&output, base); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	want := "fallback|true|12:30 PM"
	if got := output.String(); got != want {
		t.Fatalf("template output = %q, want %q", got, want)
	}
}

func TestCommonTemplateFooters(t *testing.T) {
	if ContactSupportFooter == "" || UrgentContactFooter == "" || DefaultFooter == "" {
		t.Fatal("common template footer constants must not be empty")
	}
}
