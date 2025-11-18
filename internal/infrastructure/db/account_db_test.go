package db_test

import (
	"context"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/infrastructure/db"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAccountDb_Create(t *testing.T) {
	r := db.NewAccountRepository()
	ctx := context.Background()

	acc := &domain.Account{ID: "1"}

	err := r.Create(ctx, acc)
	require.NoError(t, err)

	// повторное создание
	err = r.Create(ctx, acc)
	require.Error(t, err)
}

func TestAccountDb_Get(t *testing.T) {
	r := db.NewAccountRepository()
	ctx := context.Background()

	acc := &domain.Account{ID: "1"}
	_ = r.Create(ctx, acc)

	got, err := r.Get(ctx, "1")
	require.NoError(t, err)
	require.Equal(t, acc, got)

	_, err = r.Get(ctx, "404")
	require.Error(t, err)
}

func TestAccountDb_Update(t *testing.T) {
	r := db.NewAccountRepository()
	ctx := context.Background()

	acc := &domain.Account{ID: "1"}
	err := r.Update(ctx, acc)
	require.Error(t, err)

	_ = r.Create(ctx, acc)
	acc.AccessToken = "new"
	err = r.Update(ctx, acc)
	require.NoError(t, err)

	got, _ := r.Get(ctx, "1")
	require.Equal(t, "new", got.AccessToken)
}

func TestAccountDb_Delete(t *testing.T) {
	r := db.NewAccountRepository()
	ctx := context.Background()

	err := r.Delete(ctx, "1")
	require.Error(t, err)

	acc := &domain.Account{ID: "1"}
	_ = r.Create(ctx, acc)

	err = r.Delete(ctx, "1")
	require.NoError(t, err)

	_, err = r.Get(ctx, "1")
	require.Error(t, err)
}

func TestAccountDb_GetAll(t *testing.T) {
	r := db.NewAccountRepository()
	ctx := context.Background()

	_, err := r.GetAll(ctx)
	require.Error(t, err)

	_ = r.Create(ctx, &domain.Account{ID: "1"})
	_ = r.Create(ctx, &domain.Account{ID: "2"})

	all, err := r.GetAll(ctx)
	require.NoError(t, err)
	require.Len(t, all, 2)
}
