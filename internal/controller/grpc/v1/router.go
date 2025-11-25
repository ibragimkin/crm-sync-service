package v1

import (
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/controller/grpc/v1/gen"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service"
	"google.golang.org/grpc"
)

func NewServiceRoutes(app *grpc.Server, syncService service.Sync) {
	r := &V1{syncService: syncService}

	{
		gen.RegisterAccountServiceServer(app, r)
	}
}
