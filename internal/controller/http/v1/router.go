package v1

import (
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service"
	"github.com/go-chi/chi/v5"
)

func NewRoutes(r chi.Router, accountService service.Account, integrationService service.Integration) {
	h := V1{
		accountService:     accountService,
		integrationService: integrationService,
	}
	r.Route("/accounts", func(r chi.Router) {
		r.Post("/", h.CreateAccount)
		r.Get("/", h.GetAllAccounts)
		r.Get("/{id}", h.GetAccountByID)
		r.Put("/{id}", h.UpdateAccount)
		r.Delete("/{id}", h.DeleteAccount)
	})
	r.Route("/integrations", func(r chi.Router) {
		r.Post("/", h.CreateIntegration)
		r.Get("/{id}", h.GetIntegrationByID)
		r.Put("/{id}", h.UpdateIntegration)
		r.Delete("/{id}", h.DeleteIntegration)
	})
	r.Get("/accounts/{accountId}/integrations", h.GetIntegrationByAccountID)
}
