package v1

import (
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
}

// Utility:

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

// errorAndLog - логирует ошибку и записывает её в ответ.
// TODO: сделать полноценный логгер с уровнями.
func errorAndLog(w http.ResponseWriter, errString string, code int) {
	http.Error(w, errString, code)
	log.Printf(errString)
}
