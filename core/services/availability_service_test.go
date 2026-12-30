package services

import (
	"net/http"
	"testing"
	"time"

	"github.com/diagnoxix/adapters/db"
	"github.com/diagnoxix/core/domain"
	"github.com/diagnoxix/core/utils"
	"github.com/labstack/echo/v4"
)

func TestConvertAvailabilitySlotsToDatabaseArrays(t *testing.T) {
	location := time.FixedZone("test", 2*60*60)
	start := time.Date(2026, time.December, 30, 9, 15, 30, 123456000, location)
	end := time.Date(2026, time.December, 30, 17, 45, 0, 0, location)
	dto := &domain.CreateAvailabilityDTO{
		DiagnosticCentreID: "centre-1",
		Slots: []domain.Slots{
			{
				DayOfWeek:       "wednesday",
				StartTime:       start,
				EndTime:         end,
				MaxAppointments: 12,
				SlotDuration:    30,
				BreakTime:       10,
			},
		},
	}

	got, err := (&ServicesHandler{}).convertSlotToArrays(dto)
	if err != nil {
		t.Fatalf("convertSlotToArrays() error = %v", err)
	}
	if len(got.Column1) != 1 || got.Column1[0] != dto.DiagnosticCentreID ||
		got.Column2[0] != "wednesday" || got.Column5[0] != 12 ||
		got.Column6[0] != 30 || got.Column7[0] != 10 {
		t.Fatalf("converted fields = %#v", got)
	}
	startMicros := int64((9*3600+15*60+30)*1_000_000 + 123456)
	endMicros := int64((17*3600 + 45*60) * 1_000_000)
	if !got.Column3[0].Valid || got.Column3[0].Microseconds != startMicros ||
		!got.Column4[0].Valid || got.Column4[0].Microseconds != endMicros {
		t.Fatalf("converted times = start %#v, end %#v", got.Column3[0], got.Column4[0])
	}
}

func TestConvertManyAvailabilitySlotsToDatabaseArrays(t *testing.T) {
	start := time.Date(2026, time.December, 30, 8, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.December, 30, 16, 0, 0, 0, time.UTC)
	maxAppointments, slotDuration, breakTime := int32(8), int32(20), int32(5)
	dto := &domain.UpdateManyAvailabilityDTO{
		Slots: []domain.UpdateManyAvailabilitySlot{
			{
				DiagnosticCentreID: "centre-1",
				DayOfWeek:          "thursday",
				StartTime:          &start,
				EndTime:            &end,
				MaxAppointments:    &maxAppointments,
				SlotDuration:       &slotDuration,
				BreakTime:          &breakTime,
			},
			{DiagnosticCentreID: "centre-2", DayOfWeek: "friday"},
		},
	}
	got, err := (&ServicesHandler{}).convertUpdateManySlotToArrays(dto)
	if err != nil {
		t.Fatalf("convertUpdateManySlotToArrays() error = %v", err)
	}
	if len(got.Column1) != 2 || got.Column1[1] != "centre-2" ||
		got.Column2[0] != "thursday" || got.Column2[1] != "friday" ||
		got.Column5[0] != maxAppointments || got.Column6[0] != slotDuration ||
		got.Column7[0] != breakTime {
		t.Fatalf("converted fields = %#v", got)
	}
	if !got.Column3[0].Valid || got.Column3[0].Microseconds != 8*60*60*1_000_000 ||
		!got.Column4[0].Valid || got.Column4[0].Microseconds != 16*60*60*1_000_000 {
		t.Fatalf("converted times = start %#v, end %#v", got.Column3[0], got.Column4[0])
	}
	if got.Column3[1].Valid || got.Column4[1].Valid {
		t.Fatal("omitted times should remain invalid in database parameters")
	}
}

func TestValidateGetAvailabilityInput(t *testing.T) {
	service := &ServicesHandler{}
	tests := []struct {
		name       string
		target     string
		wantErr    bool
		wantDay    string
		wantCentre string
	}{
		{name: "centre only", target: "/availability/centre-1", wantCentre: "centre-1"},
		{name: "valid day", target: "/availability/centre-1?day_of_week=monday", wantCentre: "centre-1", wantDay: "monday"},
		{name: "missing centre", target: "/availability", wantErr: true},
		{name: "invalid day", target: "/availability/centre-1?day_of_week=Monday", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, _ := newServiceTestContext(http.MethodGet, tt.target, "")
			if tt.name == "missing centre" {
				ctx.SetParamNames("diagnostic_centre_id")
				ctx.SetParamValues("")
			} else {
				ctx.SetParamNames("diagnostic_centre_id")
				ctx.SetParamValues("centre-1")
			}
			params, err := service.validateGetAvailabilityInput(ctx)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateGetAvailabilityInput() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && (params.DiagnosticCentreID != tt.wantCentre || params.Column2 != tt.wantDay) {
				t.Fatalf("params = %#v", params)
			}
		})
	}
}

func TestValidateUpdateAvailabilityConvertsTimes(t *testing.T) {
	start := time.Date(2026, time.December, 30, 9, 15, 30, 123456000, time.UTC)
	end := time.Date(2026, time.December, 30, 17, 45, 0, 0, time.UTC)
	startDuration, maxAppointments, breakTime := int32(30), int32(12), int32(10)
	ctx, _ := newServiceTestContext(http.MethodPatch, "/", "")
	setServiceTestUser(ctx, string(db.UserEnumDIAGNOSTICCENTREOWNER))
	ctx.SetParamNames("diagnostic_centre_id", "day_of_week")
	ctx.SetParamValues("centre-1", "wednesday")
	ctx.Set(utils.ValidatedBodyDTO, &domain.UpdateAvailabilityDTO{
		StartTime:       &start,
		EndTime:         &end,
		SlotDuration:    &startDuration,
		MaxAppointments: &maxAppointments,
		BreakTime:       &breakTime,
	})

	params, err := (&ServicesHandler{}).validateUpdateAvailabilityInput(ctx)
	if err != nil {
		t.Fatalf("validateUpdateAvailabilityInput() error = %v", err)
	}
	if params.StartTime.Microseconds != int64((9*3600+15*60+30)*1_000_000+123456) ||
		params.EndTime.Microseconds != int64((17*3600+45*60)*1_000_000) ||
		params.DayOfWeek != "wednesday" || params.DiagnosticCentreID != "centre-1" ||
		params.SlotDuration != startDuration || params.MaxAppointments.Int32 != maxAppointments ||
		params.BreakTime.Int32 != breakTime {
		t.Fatalf("update availability params = %#v", params)
	}
}

func TestAvailabilityHandlersRejectMissingAuthentication(t *testing.T) {
	service := &ServicesHandler{}
	tests := []struct {
		name    string
		handler func(echo.Context) error
	}{
		{"create", service.CreateAvailability},
		{"update", service.UpdateAvailability},
		{"update many", service.UpdateManyAvailability},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, recorder := newServiceTestContext(http.MethodPost, "/", `{}`)
			err := tt.handler(ctx)
			if err == nil && recorder.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want unauthorized", recorder.Code)
			}
			if recorder.Code != http.StatusUnauthorized {
				if httpErr, ok := err.(*echo.HTTPError); !ok || httpErr.Code != http.StatusUnauthorized {
					t.Fatalf("handler error = %v, response = %d", err, recorder.Code)
				}
			}
		})
	}
}
