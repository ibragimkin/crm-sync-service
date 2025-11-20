package http

import (
	_ "embed"
	v1 "git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/controller/http/v1"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"net/http"
)

func NewRouter(accountSvc service.Account, integrationSvc service.Integration, authSvc service.Auth, contactSvc service.Contact) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	v1.AddSwagger(r)

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	v1.NewRoutes(r, accountSvc, integrationSvc, authSvc, contactSvc)

	return r
}
