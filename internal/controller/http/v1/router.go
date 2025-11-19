package v1

import (
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service"
	"github.com/go-chi/chi/v5"
)

func NewRoutes(r chi.Router, accountService service.Account, integrationService service.Integration, authService service.Auth, contactService service.Contact) {
	h := V1{
		accountService:     accountService,
		integrationService: integrationService,
		authService:        authService,
		contactService:     contactService,
	}
	r.Route("/accounts", func(r chi.Router) {
		r.Post("/", h.CreateAccount)
		r.Get("/", h.GetAllAccounts)
		r.Get("/{id}", h.GetAccountByID)
		r.Put("/{id}", h.UpdateAccount)
		r.Delete("/{id}", h.DeleteAccount)
		r.Put("/{id}/token", h.UpdateToken)
		r.Get("/{id}/contacts", h.GetAllContacts)
	})
	r.Route("/integrations", func(r chi.Router) {
		r.Post("/", h.CreateIntegration)
		r.Get("/{id}", h.GetIntegrationByID)
		r.Put("/{id}", h.UpdateIntegration)
		r.Delete("/{id}", h.DeleteIntegration)
		r.Post("/{id}/token", h.Auth)
	})
	r.Get("/accounts/{accountId}/integrations", h.GetIntegrationByAccountID)
}
