// Package api exposes the HTTP API built with Huma.
package api

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/inthepocket/home-garden-case/internal/middleware"
	"github.com/inthepocket/home-garden-case/internal/service"
)

// Services bundles the business services used by the handlers.
type Services struct {
	Users   *service.UserService
	Gardens *service.GardenService
	Plants  *service.PlantService
}

// NewConfig returns the OpenAPI configuration.
func NewConfig(port int) huma.Config {
	cfg := huma.DefaultConfig("ITP Home Garden API", "1.0.0")
	cfg.Info.Description = "API documentation for ITP Home Garden application"
	// Keep response bodies identical to the original contract: no "$schema" property.
	cfg.CreateHooks = nil
	cfg.Servers = []*huma.Server{{
		URL:         fmt.Sprintf("http://localhost:%d", port),
		Description: "Development server",
	}}
	return cfg
}

// Register adds all routes to the Huma API.
func Register(humaAPI huma.API, svc Services, log *slog.Logger) {
	registerUsers(humaAPI, svc.Users, log)
	registerGardens(humaAPI, svc.Gardens, log)
	registerPlants(humaAPI, svc.Plants, log)
}

// New builds the full HTTP handler: routes, docs and chaos middleware.
func New(port int, svc Services, chaos middleware.ChaosConfig, log *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	humaAPI := humago.New(mux, NewConfig(port))
	Register(humaAPI, svc, log)
	// Huma's /openapi.yaml is served with a vendor content type, so browsers
	// download it. Serve the same spec as plain text so it opens inline.
	mux.HandleFunc("GET /openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		spec, err := humaAPI.OpenAPI().YAML()
		if err != nil {
			http.Error(w, "failed to render spec", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write(spec)
	})
	return middleware.Chaos(chaos)(mux)
}

func detail(loc, msg string, value any) error {
	return &huma.ErrorDetail{Location: loc, Message: msg, Value: value}
}

// emptyOutput is the response of operations that return no body.
type emptyOutput struct{}
