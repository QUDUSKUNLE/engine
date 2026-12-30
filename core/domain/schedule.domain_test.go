package domain

import (
	"testing"

	"github.com/diagnoxix/adapters/db"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

func TestCreateScheduleDTOValidation(t *testing.T) {
	validate := validator.New()
	valid := CreateScheduleDTO{
		DiagnosticCentreID: uuid.New(),
		ScheduleTime:       "2026-01-02T15:04:05.000Z",
		TestType:           "BLOOD_TEST",
		Doctor:             db.DoctorMale,
	}
	if err := validate.Struct(valid); err != nil {
		t.Fatalf("valid schedule failed validation: %v", err)
	}

	tests := []struct {
		name string
		edit func(*CreateScheduleDTO)
	}{
		{name: "invalid centre ID", edit: func(dto *CreateScheduleDTO) { dto.DiagnosticCentreID = uuid.Nil }},
		{name: "invalid datetime", edit: func(dto *CreateScheduleDTO) { dto.ScheduleTime = "not-a-date" }},
		{name: "unsupported test", edit: func(dto *CreateScheduleDTO) { dto.TestType = "UNKNOWN" }},
		{name: "unsupported doctor", edit: func(dto *CreateScheduleDTO) { dto.Doctor = "Unknown" }},
		{name: "unsupported acceptance status", edit: func(dto *CreateScheduleDTO) { dto.ScheduleAcceptanceStatus = "UNKNOWN" }},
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

func TestUpdateScheduleDTOValidation(t *testing.T) {
	validate := validator.New()
	valid := UpdateScheduleDTO{
		DiagnosticCentreID: uuid.New(),
		ScheduleTime:       "2026-01-02T15:04:05Z",
		TestType:           "MRI",
		ScheduleStatus:     db.ScheduleStatus("SCHEDULED"),
		Doctor:             db.DoctorFemale,
	}
	if err := validate.Struct(valid); err != nil {
		t.Fatalf("valid schedule update failed validation: %v", err)
	}

	tests := []struct {
		name string
		edit func(*UpdateScheduleDTO)
	}{
		{name: "invalid centre ID", edit: func(dto *UpdateScheduleDTO) { dto.DiagnosticCentreID = uuid.Nil }},
		{name: "invalid datetime", edit: func(dto *UpdateScheduleDTO) { dto.ScheduleTime = "not-a-date" }},
		{name: "unsupported test", edit: func(dto *UpdateScheduleDTO) { dto.TestType = "UNKNOWN" }},
		{name: "unsupported status", edit: func(dto *UpdateScheduleDTO) { dto.ScheduleStatus = "PENDING" }},
		{name: "unsupported doctor", edit: func(dto *UpdateScheduleDTO) { dto.Doctor = "Unknown" }},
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

func TestScheduleQueryValidation(t *testing.T) {
	validate := validator.New()
	scheduleID, centreID := uuid.New(), uuid.New()

	if err := validate.Struct(GetDiagnosticScheduleParamDTO{ScheduleID: scheduleID}); err != nil {
		t.Fatalf("valid schedule ID failed validation: %v", err)
	}
	if err := validate.Struct(GetDiagnosticScheduleByCentreParamDTO{
		ScheduleID: scheduleID, DiagnosticCentreID: centreID,
	}); err != nil {
		t.Fatalf("valid schedule-by-centre request failed validation: %v", err)
	}
	if err := validate.Struct(GetDiagnosticSchedulesByCentreParamDTO{
		DiagnosticCentreID: centreID,
		StartDate:          "2026-01-01",
		EndDate:            "2026-01-31",
		Status:             "ACCEPTED",
	}); err != nil {
		t.Fatalf("valid schedules query failed validation: %v", err)
	}
	if err := validate.Struct(UpdateDiagnosticScheduleByCentreDTO{AcceptanceStatus: "REJECTED"}); err != nil {
		t.Fatalf("valid acceptance update failed validation: %v", err)
	}

	if err := validate.Struct(GetDiagnosticSchedulesByCentreParamDTO{
		DiagnosticCentreID: centreID, StartDate: "01/01/2026",
	}); err == nil {
		t.Fatal("expected invalid start date to fail validation")
	}
	if err := validate.Struct(GetDiagnosticSchedulesByCentreParamDTO{
		DiagnosticCentreID: centreID, Status: "SCHEDULED",
	}); err == nil {
		t.Fatal("expected invalid query status to fail validation")
	}
	if err := validate.Struct(UpdateDiagnosticScheduleByCentreDTO{}); err == nil {
		t.Fatal("expected missing acceptance status to fail validation")
	}
}
