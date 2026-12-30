package services

import (
	"net/http"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestScheduleHandlersRejectMissingAuthentication(t *testing.T) {
	service := &ServicesHandler{}
	tests := []struct {
		name    string
		handler func(echo.Context) error
	}{
		{"get one", service.GetDiagnosticSchedule},
		{"get many", service.GetDiagnosticSchedules},
		{"update", service.UpdateDiagnosticSchedule},
		{"get by centre", service.GetDiagnosticScheduleByCentre},
		{"get many by centre", service.GetDiagnosticSchedulesByCentre},
		{"update by centre", service.UpdateDiagnosticScheduleByCentre},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, recorder := newServiceTestContext(http.MethodGet, "/", "")
			err := tt.handler(ctx)
			if recorder.Code != http.StatusUnauthorized {
				if httpErr, ok := err.(*echo.HTTPError); !ok || httpErr.Code != http.StatusUnauthorized {
					t.Fatalf("status = %d, handler error = %v; want unauthorized", recorder.Code, err)
				}
			}
		})
	}
}
