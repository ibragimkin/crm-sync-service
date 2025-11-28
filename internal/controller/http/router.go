package http

import (
	_ "embed"
	"net/http"

	v1 "git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/controller/http/v1"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(accountSvc service.Account, integrationSvc service.Integration, authSvc service.Auth, contactSvc service.Contact, syncSvc service.Sync, producerSvc service.Producer) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	v1.NewRoutes(r, accountSvc, integrationSvc, authSvc, contactSvc, syncSvc, producerSvc)

	return r
}
