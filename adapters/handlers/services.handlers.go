package handlers

import "github.com/diagnoxix/core/services"

type HTTPHandler struct {
	service services.ServicesHandler
}

// HTTPAdapter adapts the application services for HTTP handlers.
func HTTPAdapter(serviceHandler *services.ServicesHandler) *HTTPHandler {
	return &HTTPHandler{
		service: *serviceHandler,
	}
}

// HttpAdapter is retained for compatibility; use HTTPAdapter.
// Deprecated: use HTTPAdapter.
//
//revive:disable:var-naming
func HttpAdapter(serviceHandler *services.ServicesHandler) *HTTPHandler {
	return HTTPAdapter(serviceHandler)
}

//revive:enable:var-naming
