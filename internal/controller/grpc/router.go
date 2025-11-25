package grpc

import (
	v1 "git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/controller/grpc/v1"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// NewRouter -.
func NewRouter(app *grpc.Server, syncService service.Sync) {
	{
		v1.NewServiceRoutes(app, syncService)
	}

	reflection.Register(app)
}
