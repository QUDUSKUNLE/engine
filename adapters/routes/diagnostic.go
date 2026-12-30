package routes

import (
	"net/http"

	"github.com/diagnoxix/adapters/handlers"
	"github.com/diagnoxix/core/domain"
	"github.com/labstack/echo/v4"
)

// DiagnosticRoutes registers all diagnostic centre-related routes
func DiagnosticRoutes(group *echo.Group, handler *handlers.HTTPHandler) {
	routes := append(diagnosticRoutes(handler), diagnosticManagementRoutes(handler)...)
	registerRoutes(group, routes)
}

func diagnosticRoutes(handler *handlers.HTTPHandler) []routeConfig {
	diagnosticGroup := []routeConfig{
		{
			method:      http.MethodPost,
			path:        "/diagnostic_centres",
			handler:     handler.CreateDiagnostic,
			factory:     func() interface{} { return &domain.CreateDiagnosticDTO{} },
			description: "Create a diagnostic centre",
		},
		{
			method:  http.MethodPost,
			path:    "/diagnostic_centres/managers",
			handler: handler.CreateDiagnosticCentreManager,
			factory: func() interface{} {
				return &domain.DiagnosticCentreManagerRegisterDTO{}
			},
			description: "Create a diagnostic centre manager",
		},
		{
			method:  http.MethodGet,
			path:    "/diagnostic_centres/managers",
			handler: handler.GetDiagnosticCentresByManager,
			factory: func() interface{} {
				return &domain.PaginationQueryDTO{}
			},
			description: "Get Diagnostic Centre Managers",
		},
		{
			method:  http.MethodPost,
			path:    "/diagnostic_centres/assign",
			handler: handler.AssignManager,
			factory: func() interface{} {
				return &domain.UpdateDiagnosticManagerDTO{}
			},
			description: "Assign a manager to a centre manager",
		},
		{
			method:  http.MethodPost,
			path:    "/diagnostic_centres/unassign",
			handler: handler.UnAssignManager,
			factory: func() interface{} {
				return &domain.UnAssignDiagnosticManagerDTO{}
			},
			description: "Un assign a manager to a centre manager",
		},
		{
			method:  http.MethodGet,
			path:    "/diagnostic_centres",
			handler: handler.SearchDiagnosticCentre,
			factory: func() interface{} {
				return &domain.SearchDiagnosticCentreQueryDTO{}
			},
			description: "List diagnostic centres",
		},
	}

	return diagnosticGroup
}

func diagnosticManagementRoutes(handler *handlers.HTTPHandler) []routeConfig {
	diagnosticGroup := []routeConfig{
		{
			method:  http.MethodGet,
			path:    "/diagnostic_centres/:diagnostic_centre_id",
			handler: handler.GetDiagnosticCentre,
			factory: func() interface{} {
				return &domain.GetDiagnosticParamDTO{}
			},
			description: "Get diagnostic centre by diagnostic_centre_id",
		},
		{
			method:  http.MethodGet,
			path:    "/diagnostic_centres/owner",
			handler: handler.GetDiagnosticCentresByOwner,
			factory: func() interface{} {
				return &domain.GetOwnerDiagnosticCentresQueryDTO{}
			},
			description: "Get Owner diagnostic centres",
		},
		{
			method:      http.MethodPut,
			path:        "/diagnostic_centres/:diagnostic_centre_id",
			handler:     handler.UpdateDiagnosticCentre,
			factory:     func() interface{} { return &domain.UpdateDiagnosticBodyDTO{} },
			description: "Update diagnostic centre",
		},
		{
			method:      http.MethodDelete,
			path:        "/diagnostic_centres/:diagnostic_centre_id",
			handler:     handler.DeleteDiagnosticCentre,
			factory:     func() interface{} { return &domain.PaginationQueryDTO{} },
			description: "Delete diagnostic centre",
		},
		{
			method:      http.MethodGet,
			path:        "/diagnostic_centres/:diagnostic_centre_id/diagnostic_schedules",
			handler:     handler.GetDiagnosticCentreSchedules,
			factory:     func() interface{} { return &domain.GetDiagnosticSchedulesByCentreParamDTO{} },
			description: "Get Diagnostic centre schedules",
		},
		{
			method:      http.MethodPost,
			path:        "/diagnostic_centres_owner/kyc",
			handler:     handler.SubmitKYC,
			factory:     func() interface{} { return &domain.UpgradeDTO{} },
			description: "Submit diagnostic owner kyc",
		},
	}

	return diagnosticGroup
}
