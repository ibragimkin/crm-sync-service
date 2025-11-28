package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/worker"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	myWorker := worker.NewWorker()
	myWorker.Run(ctx)
}
