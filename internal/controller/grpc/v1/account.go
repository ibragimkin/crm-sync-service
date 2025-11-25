package v1

import (
	"context"
	"fmt"

	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/controller/grpc/v1/gen"
)

func (r *V1) UnsubscribeAccount(ctx context.Context, request *gen.UnsubscribeAccountRequest) (*gen.UnsubscribeAccountResponse, error) {
	err := r.syncService.UnsubscribeAccount(ctx, request.GetAccountId())
	if err != nil {
		return nil, fmt.Errorf("error unsubscribing account: %w", err)
	}
	return &gen.UnsubscribeAccountResponse{
		Done:    true,
		Message: "unsubscribed",
	}, nil
}
