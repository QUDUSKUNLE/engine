package domain

import (
	"reflect"
	"testing"

	"github.com/diagnoxix/adapters/db"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

func newDiagnosticValidator(t *testing.T) *validator.Validate {
	t.Helper()
	validate := validator.New(validator.WithRequiredStructEnabled())
	if err := validate.RegisterValidation("min_one", func(field validator.FieldLevel) bool {
		value := field.Field()
		switch value.Kind() {
		case reflect.Slice, reflect.Array, reflect.Map:
			return value.Len() > 0
		default:
			return false
		}
	}); err != nil {
		t.Fatalf("register min_one validator: %v", err)
	}
	return validate
}

func TestPaginationQueryDTO(t *testing.T) {
	pagination := &PaginationQueryDTO{}
	if got := pagination.GetLimit(); got != 20 {
		t.Fatalf("default limit = %d, want 20", got)
	}
	if got := pagination.GetOffset(); got != 0 {
		t.Fatalf("default offset = %d, want 0", got)
	}

	pagination.SetLimit(10)
	pagination.SetPage(3)
	if got := pagination.GetLimit(); got != 10 {
		t.Fatalf("limit = %d, want 10", got)
	}
	if got := pagination.GetOffset(); got != 20 {
		t.Fatalf("offset = %d, want 20", got)
	}

	pagination.SetOffset(40)
	if pagination.Page != 5 {
		t.Fatalf("page after SetOffset(40) = %d, want 5", pagination.Page)
	}
	if got := pagination.GetOffset(); got != 40 {
		t.Fatalf("offset after SetOffset(40) = %d, want 40", got)
	}
}

func TestCreateDiagnosticDTOValidation(t *testing.T) {
	validate := newDiagnosticValidator(t)
	valid := CreateDiagnosticDTO{
		DiagnosticCentreName: "Central Diagnostic Centre",
		Latitude:             6.5244,
		Longitude:            3.3792,
		Address: Address{
			Street: "10 Main Street", City: "Lagos", State: "Lagos", Country: "Nigeria",
		},
		Contact: Contact{
			Phone: []string{"+2348000000000"}, Email: "clinic@example.com",
		},
		Doctors:        []db.Doctor{db.DoctorMale},
		AvailableTests: []TestPrices{{TestType: "BLOOD_TEST", Price: 500}},
	}
	if err := validate.Struct(valid); err != nil {
		t.Fatalf("valid diagnostic centre failed validation: %v", err)
	}

	tests := []struct {
		name string
		edit func(*CreateDiagnosticDTO)
	}{
		{name: "short name", edit: func(dto *CreateDiagnosticDTO) { dto.DiagnosticCentreName = "Centre" }},
		{name: "latitude out of range", edit: func(dto *CreateDiagnosticDTO) { dto.Latitude = 91 }},
		{name: "longitude out of range", edit: func(dto *CreateDiagnosticDTO) { dto.Longitude = -181 }},
		{name: "missing nested address", edit: func(dto *CreateDiagnosticDTO) { dto.Address = Address{} }},
		{name: "invalid contact email", edit: func(dto *CreateDiagnosticDTO) { dto.Contact.Email = "invalid" }},
		{name: "missing phone", edit: func(dto *CreateDiagnosticDTO) { dto.Contact.Phone = nil }},
		{name: "unsupported doctor", edit: func(dto *CreateDiagnosticDTO) { dto.Doctors = []db.Doctor{"Unknown"} }},
		{name: "unsupported test", edit: func(dto *CreateDiagnosticDTO) { dto.AvailableTests[0].TestType = "UNKNOWN" }},
		{name: "price below minimum", edit: func(dto *CreateDiagnosticDTO) { dto.AvailableTests[0].Price = 499 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dto := valid
			dto.Doctors = append([]db.Doctor(nil), valid.Doctors...)
			dto.AvailableTests = append([]TestPrices(nil), valid.AvailableTests...)
			tt.edit(&dto)
			if err := validate.Struct(dto); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestDiagnosticQueryValidation(t *testing.T) {
	validate := newDiagnosticValidator(t)
	id := uuid.NewString()

	if err := validate.Struct(GetDiagnosticParamDTO{DiagnosticCentreID: id}); err != nil {
		t.Fatalf("valid diagnostic ID failed validation: %v", err)
	}
	if err := validate.Struct(SearchDiagnosticCentreQueryDTO{DayOfWeek: "monday"}); err != nil {
		t.Fatalf("valid search query failed validation: %v", err)
	}
	if err := validate.Struct(GetDiagnosticRecordsParamDTO{
		DiagnosticCentreID: id, StartDate: "2026-01-01", EndDate: "2026-01-31",
		DocumentType: "LAB_REPORT",
	}); err != nil {
		t.Fatalf("valid records query failed validation: %v", err)
	}

	tests := []struct {
		name  string
		value interface{}
	}{
		{name: "invalid diagnostic ID", value: GetDiagnosticParamDTO{DiagnosticCentreID: "bad-id"}},
		{name: "invalid search test", value: SearchDiagnosticCentreQueryDTO{DayOfWeek: "monday", Test: "UNKNOWN"}},
		{name: "invalid day", value: SearchDiagnosticCentreQueryDTO{DayOfWeek: "funday"}},
		{name: "invalid records date", value: GetDiagnosticRecordsParamDTO{DiagnosticCentreID: id, StartDate: "01-01-2026"}},
		{name: "invalid document type", value: GetDiagnosticRecordsParamDTO{DiagnosticCentreID: id, DocumentType: "UNKNOWN"}},
		{name: "invalid manager centre ID", value: UpdateDiagnosticManagerDTO{ID: uuid.Nil, ManagerID: uuid.New()}},
		{name: "invalid unassign centre ID", value: UnAssignDiagnosticManagerDTO{ID: uuid.Nil}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := validate.Struct(tt.value); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}
