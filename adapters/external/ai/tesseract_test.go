package ai

import (
	"context"
	"testing"

	"github.com/diagnoxix/core/ports"
)

func TestParseHOCR(t *testing.T) {
	hocr := `
		<html><body>
			<span class="ocrx_word" title="bbox 10 20 30 40; x_wconf 95">glucose</span>
			<span class="ocrx_word" title="bbox 40 50 60 70; x_wconf 79">low-confidence</span>
		</body></html>`

	got := parseHOCR(hocr)
	want := []ports.OCRWord{{
		Text:       "glucose",
		Confidence: 95,
		BBox:       [4]int{10, 20, 30, 40},
	}}

	if len(got) != len(want) {
		t.Fatalf("parseHOCR() returned %d words, want %d: %#v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("parseHOCR()[%d] = %#v, want %#v", i, got[i], want[i])
		}
	}
}

func TestParseHOCRMalformedOrEmpty(t *testing.T) {
	tests := []string{"", "<html><body>", "plain text"}
	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			if got := parseHOCR(input); len(got) != 0 {
				t.Errorf("parseHOCR() = %#v, want no words", got)
			}
		})
	}
}

func TestTesseractOCRParseReturnsEmptyWithoutHOCR(t *testing.T) {
	ocr := NewTesseractOCR()

	got, err := ocr.Parse(context.Background(), []byte("image data"))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("Parse() = %#v, want empty slice", got)
	}
}
