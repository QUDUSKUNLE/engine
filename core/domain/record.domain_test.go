package domain

import (
	"testing"

	"github.com/diagnoxix/adapters/db"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

func TestCreateMedicalRecordDTOValidation(t *testing.T) {
	validate := validator.New()
	valid := CreateMedicalRecordDTO{
		PatientID: uuid.New(), DiagnosticCentreID: uuid.New(), ScheduleID: uuid.New(),
		Title: "Complete blood count", DocumentType: db.DocumentType("LAB_REPORT"),
		SharedUntil: "2026-12-31",
	}
	if err := validate.Struct(valid); err != nil {
		t.Fatalf("valid record failed validation: %v", err)
	}

	tests := []struct {
		name string
		edit func(*CreateMedicalRecordDTO)
	}{
		{name: "missing patient ID", edit: func(dto *CreateMedicalRecordDTO) { dto.PatientID = uuid.Nil }},
		{name: "missing centre ID", edit: func(dto *CreateMedicalRecordDTO) { dto.DiagnosticCentreID = uuid.Nil }},
		{name: "missing schedule ID", edit: func(dto *CreateMedicalRecordDTO) { dto.ScheduleID = uuid.Nil }},
		{name: "title too short", edit: func(dto *CreateMedicalRecordDTO) { dto.Title = "short" }},
		{name: "invalid document type", edit: func(dto *CreateMedicalRecordDTO) { dto.DocumentType = "UNKNOWN" }},
		{name: "invalid share date", edit: func(dto *CreateMedicalRecordDTO) { dto.SharedUntil = "12/31/2026" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dto := valid
			tt.edit(&dto)
			if err := validate.Struct(dto); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestMedicalRecordRequestValidation(t *testing.T) {
	validate := validator.New()
	recordID, centreID := uuid.New(), uuid.New()

	if err := validate.Struct(GetMedicalRecordParamsDTO{RecordID: recordID}); err != nil {
		t.Fatalf("valid get record request failed validation: %v", err)
	}
	if err := validate.Struct(GetUploaderMedicalRecordParamsDTO{
		RecordID: recordID, DiagnosticCentreID: centreID,
	}); err != nil {
		t.Fatalf("valid uploader record request failed validation: %v", err)
	}
	if err := validate.Struct(GetUploaderMedicalRecordsParamQueryDTO{
		DiagnosticCentreID: centreID,
	}); err != nil {
		t.Fatalf("valid uploader records query failed validation: %v", err)
	}
	if err := validate.Struct(UpdateMedicalRecordDTO{
		RecordID: recordID, UploaderID: centreID,
		Title: "Updated medical record", DocumentType: db.DocumentType("IMAGING"),
	}); err != nil {
		t.Fatalf("valid record update failed validation: %v", err)
	}

	if err := validate.Struct(GetUploaderMedicalRecordParamsDTO{RecordID: recordID}); err == nil {
		t.Fatal("expected missing diagnostic centre ID to fail validation")
	}
	if err := validate.Struct(UpdateMedicalRecordDTO{RecordID: recordID, UploaderID: centreID, Title: "Short"}); err == nil {
		t.Fatal("expected short title to fail validation")
	}
}
