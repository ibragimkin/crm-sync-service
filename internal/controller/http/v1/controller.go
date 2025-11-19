package v1

import (
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service"
)

type V1 struct {
	accountService     service.Account
	integrationService service.Integration
	authService        service.Auth
	contactService     service.Contact
}
