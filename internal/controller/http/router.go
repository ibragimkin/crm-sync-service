package http

import (
	"account-service/internal/application/service"
	v1 "account-service/internal/controller/http/v1"
	_ "embed"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	swagmiddleware "github.com/go-openapi/runtime/middleware"
	"net/http"
)

//go:embed v1/docs/openapi.yaml
var OpenAPISpec []byte

func NewRouter(accountSvc service.Account, integrationSvc service.Integration) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/swagger/openapi.yml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		_, _ = w.Write(OpenAPISpec)
	})

	swaggerOpts := swagmiddleware.SwaggerUIOpts{
		SpecURL: "/swagger/openapi.yml",
		Path:    "/swagger",
	}

	swaggerHandler := swagmiddleware.SwaggerUI(swaggerOpts, nil)

	r.Handle("/swagger", swaggerHandler)
	r.Handle("/swagger/*", swaggerHandler)

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	v1.NewRoutes(r, accountSvc, integrationSvc)

	return r
}
