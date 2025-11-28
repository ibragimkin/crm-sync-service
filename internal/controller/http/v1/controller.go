package v1

import (
	"errors"
	"fmt"
	"log"
	"net/http"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service"
	"github.com/hashicorp/go-multierror"
)

type V1 struct {
	accountService     service.Account
	integrationService service.Integration
	authService        service.Auth
	contactService     service.Contact
	syncService        service.Sync
	producerService    service.Producer
}

// Utility:

// parseParameters - парсит запросы, где несколько ключей в форме ?a=x&b=x&c=x
func parseParameters(r *http.Request, keys []string) ([]string, error) {
	errs := &multierror.Error{}
	result := make([]string, 0)
	for _, key := range keys {
		value := r.URL.Query().Get(key)
		if value == "" {
			errs = multierror.Append(errs, fmt.Errorf("missing %s parameter", key))
		} else {
			result = append(result, value)
		}
	}
	return result, errs.ErrorOrNil()
}

// errorAndLog - логирует ошибку и записывает её в ответ. Поправляет код ошибки при необходимости.
// TODO: сделать полноценный логгер с уровнями.
func errorAndLog(w http.ResponseWriter, err error, code int) {
	switch {
	case errors.Is(err, service.ErrorNotFound):
		code = http.StatusNotFound
	case errors.Is(err, service.ErrorConflict):
		code = http.StatusConflict
	case errors.Is(err, service.ErrorTimeout):
		code = http.StatusRequestTimeout
	}
	http.Error(w, err.Error(), code)
	log.Printf("%v: %s", code, err.Error())
}
