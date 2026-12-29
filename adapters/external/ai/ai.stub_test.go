package ai

import (
	"context"
	"testing"
)

func TestAIAdapterStubsPanic(t *testing.T) {
	tests := []struct {
		name string
		call func()
	}{
		{
			name: "automated report",
			call: func() {
				_, _ = NewAutomatedReport().Generate(context.Background(), map[string]interface{}{"report": "test"})
			},
		},
		{
			name: "decision support",
			call: func() {
				_, _ = NewDecisionSupport().Recommend(context.Background(), "patient-1")
			},
		},
		{
			name: "image analysis",
			call: func() {
				_, _ = NewImageAnalysis().Analyze(context.Background(), "/tmp/image.png")
			},
		},
		{
			name: "package analysis",
			call: func() {
				_, _ = NewPackageAnalysis().AnalyzePackage(context.Background(), map[string]interface{}{"panel": "cbc"})
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("call did not panic")
				}
			}()
			tt.call()
		})
	}
}
