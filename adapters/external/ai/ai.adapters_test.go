package ai

import (
	"context"
	"reflect"
	"testing"
)

func TestNewAIAdaptorAppliesOptions(t *testing.T) {
	ocr := NewTesseractOCR()
	anomaly := NewAnomalyDetection()
	report := NewAutomatedReport()
	decision := NewDecisionSupport()
	analysis := NewImageAnalysis()
	pkg := NewPackageAnalysis()

	adaptor := NewAIAdaptor(
		"test-key",
		WithOCR(ocr),
		WithAnomalyDetector(anomaly),
		WithReportGenerator(report),
		WithDecisionSupport(decision),
		WithImageAnalyzer(analysis),
		WithPackageAnalyzer(pkg),
	)

	if adaptor.open_api_key != "test-key" {
		t.Fatalf("open_api_key = %q, want %q", adaptor.open_api_key, "test-key")
	}
	if adaptor.OCR != ocr {
		t.Error("OCR option did not set the OCR adapter")
	}
	if adaptor.Anomaly != anomaly {
		t.Error("WithAnomalyDetector did not set the anomaly adapter")
	}
	if adaptor.Report != report {
		t.Error("WithReportGenerator did not set the report adapter")
	}
	if adaptor.Decision != decision {
		t.Error("WithDecisionSupport did not set the decision adapter")
	}
	if adaptor.Analysis != analysis {
		t.Error("WithImageAnalyzer did not set the image analysis adapter")
	}
	if adaptor.Package != pkg {
		t.Error("WithPackageAnalyzer did not set the package adapter")
	}
}

func TestNewAIAdaptorWithoutOptions(t *testing.T) {
	adaptor := NewAIAdaptor("test-key")
	if adaptor == nil {
		t.Fatal("NewAIAdaptor() returned nil")
	}
	if adaptor.open_api_key != "test-key" {
		t.Fatalf("open_api_key = %q, want %q", adaptor.open_api_key, "test-key")
	}
}

func TestAIAdapterConstructors(t *testing.T) {
	if NewTesseractOCR() == nil {
		t.Error("NewTesseractOCR() returned nil")
	}
	if NewAnomalyDetection() == nil {
		t.Error("NewAnomalyDetection() returned nil")
	}
	if NewAutomatedReport() == nil {
		t.Error("NewAutomatedReport() returned nil")
	}
	if NewDecisionSupport() == nil {
		t.Error("NewDecisionSupport() returned nil")
	}
	if NewImageAnalysis() == nil {
		t.Error("NewImageAnalysis() returned nil")
	}
	if NewPackageAnalysis() == nil {
		t.Error("NewPackageAnalysis() returned nil")
	}
}

func TestAnomalyDetectionDetect(t *testing.T) {
	detector := NewAnomalyDetection()

	got, err := detector.Detect(context.Background(), []float64{1, 2, 3})
	if err != nil {
		t.Fatalf("Detect() error = %v", err)
	}
	if got == nil {
		t.Fatal("Detect() returned nil; want an empty slice")
	}
	if !reflect.DeepEqual(got, []string{}) {
		t.Fatalf("Detect() = %#v, want empty slice", got)
	}
}
