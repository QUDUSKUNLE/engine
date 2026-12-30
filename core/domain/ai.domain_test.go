package domain

import (
	"testing"

	"github.com/go-playground/validator/v10"
)

func TestLabTestValidation(t *testing.T) {
	validate := validator.New()
	valid := LabTest{
		PatientID: "patient-1", DiagnosticCentreID: "centre-1", TestName: "Blood count",
		Results:         map[string]string{"hemoglobin": "13.5"},
		ReferenceRanges: map[string]string{"hemoglobin": "12-16"},
	}

	if err := validate.Struct(valid); err != nil {
		t.Fatalf("valid lab test failed validation: %v", err)
	}

	tests := []struct {
		name string
		edit func(*LabTest)
	}{
		{name: "patient id required", edit: func(test *LabTest) { test.PatientID = "" }},
		{name: "centre id required", edit: func(test *LabTest) { test.DiagnosticCentreID = "" }},
		{name: "test name required", edit: func(test *LabTest) { test.TestName = "" }},
		{name: "results required", edit: func(test *LabTest) { test.Results = nil }},
		{name: "reference ranges required", edit: func(test *LabTest) { test.ReferenceRanges = nil }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			test := valid
			tt.edit(&test)
			if err := validate.Struct(test); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestSymptomAnalysisRequestValidation(t *testing.T) {
	validate := validator.New()
	valid := SymptomAnalysisRequest{
		Symptoms: []string{"headache"}, Age: 1, Gender: "female",
	}
	if err := validate.Struct(valid); err != nil {
		t.Fatalf("valid request failed validation: %v", err)
	}

	tests := []struct {
		name  string
		edit  func(*SymptomAnalysisRequest)
		valid bool
	}{
		{name: "age upper bound", edit: func(req *SymptomAnalysisRequest) { req.Age = 120 }, valid: true},
		{name: "gender other", edit: func(req *SymptomAnalysisRequest) { req.Gender = "other" }, valid: true},
		{name: "empty symptoms", edit: func(req *SymptomAnalysisRequest) { req.Symptoms = nil }},
		{name: "age missing", edit: func(req *SymptomAnalysisRequest) { req.Age = 0 }},
		{name: "age too high", edit: func(req *SymptomAnalysisRequest) { req.Age = 121 }},
		{name: "invalid gender", edit: func(req *SymptomAnalysisRequest) { req.Gender = "unknown" }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := valid
			tt.edit(&req)
			err := validate.Struct(req)
			if tt.valid && err != nil {
				t.Fatalf("expected valid request, got error: %v", err)
			}
			if !tt.valid && err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestReportSummaryRequestValidation(t *testing.T) {
	validate := validator.New()

	if err := validate.Struct(ReportSummaryRequest{MedicalReport: "report", PatientFriendly: true}); err != nil {
		t.Fatalf("valid request failed validation: %v", err)
	}
	if err := validate.Struct(ReportSummaryRequest{PatientFriendly: true}); err == nil {
		t.Fatal("expected missing medical report to fail validation")
	}
}

func TestMedicalImageAnalysisRequestValidation(t *testing.T) {
	validate := validator.New()
	valid := MedicalImageAnalysisRequest{
		ImageURL: "https://example.com/image.jpg", ImageType: "XRAY",
		BodyPart: "chest", PatientAge: 120, PatientGender: "female",
	}
	if err := validate.Struct(valid); err != nil {
		t.Fatalf("valid request failed validation: %v", err)
	}

	tests := []struct {
		name string
		edit func(*MedicalImageAnalysisRequest)
	}{
		{name: "invalid URL", edit: func(req *MedicalImageAnalysisRequest) { req.ImageURL = "not a URL" }},
		{name: "unsupported image type", edit: func(req *MedicalImageAnalysisRequest) { req.ImageType = "PET_SCAN" }},
		{name: "missing body part", edit: func(req *MedicalImageAnalysisRequest) { req.BodyPart = "" }},
		{name: "age missing", edit: func(req *MedicalImageAnalysisRequest) { req.PatientAge = 0 }},
		{name: "age too high", edit: func(req *MedicalImageAnalysisRequest) { req.PatientAge = 121 }},
		{name: "unsupported gender", edit: func(req *MedicalImageAnalysisRequest) { req.PatientGender = "other" }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := valid
			tt.edit(&req)
			if err := validate.Struct(req); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}
