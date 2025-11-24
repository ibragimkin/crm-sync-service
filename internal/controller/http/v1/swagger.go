package v1

import (
	_ "embed"
	"net/http"

	"github.com/go-chi/chi/v5"
	swagmiddleware "github.com/go-openapi/runtime/middleware"
)

//go:embed docs/openapi.yaml
var OpenAPISpec []byte

func AddSwagger(r chi.Router) {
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
}
