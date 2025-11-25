package v1

import (
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/controller/grpc/v1/gen"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service"
)

// V1 -.
type V1 struct {
	gen.AccountServiceServer
	accountService service.Account
	syncService    service.Sync
}
