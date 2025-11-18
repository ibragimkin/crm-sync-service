package db_test

import (
	"context"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/infrastructure/db"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIntegrationDb_Create(t *testing.T) {
	r := db.NewIntegrationRepository()
	ctx := context.Background()

	integ := &domain.Integration{ID: "i1", AccountID: "a1"}

	err := r.Create(ctx, integ)
	require.NoError(t, err)

	err = r.Create(ctx, integ)
	require.Error(t, err)
}

func TestIntegrationDb_Get(t *testing.T) {
	r := db.NewIntegrationRepository()
	ctx := context.Background()

	integ := &domain.Integration{ID: "i1", AccountID: "a1"}
	_ = r.Create(ctx, integ)

	got, err := r.Get(ctx, "i1")
	require.NoError(t, err)
	require.Equal(t, integ, got)

	_, err = r.Get(ctx, "404")
	require.Error(t, err)
}

func TestIntegrationDb_Update(t *testing.T) {
	r := db.NewIntegrationRepository()
	ctx := context.Background()

	integ := &domain.Integration{ID: "i1", AccountID: "a1"}

	err := r.Update(ctx, integ)
	require.Error(t, err)

	_ = r.Create(ctx, integ)
	integ.SecretKey = "updated"

	err = r.Update(ctx, integ)
	require.NoError(t, err)

	got, _ := r.Get(ctx, "i1")
	require.Equal(t, "updated", got.SecretKey)
}

func TestIntegrationDb_Delete(t *testing.T) {
	r := db.NewIntegrationRepository()
	ctx := context.Background()

	err := r.Delete(ctx, "i1")
	require.Error(t, err)

	integ := &domain.Integration{ID: "i1", AccountID: "a1"}
	_ = r.Create(ctx, integ)

	err = r.Delete(ctx, "i1")
	require.NoError(t, err)

	_, err = r.Get(ctx, "i1")
	require.Error(t, err)
}

func TestIntegrationDb_GetByAccountId(t *testing.T) {
	r := db.NewIntegrationRepository()
	ctx := context.Background()

	_, err := r.GetByAccountId(ctx, "a1")
	require.Error(t, err)

	_ = r.Create(ctx, &domain.Integration{ID: "i1", AccountID: "a1"})
	_ = r.Create(ctx, &domain.Integration{ID: "i2", AccountID: "a1"})
	_ = r.Create(ctx, &domain.Integration{ID: "i3", AccountID: "a2"})

	list, err := r.GetByAccountId(ctx, "a1")
	require.NoError(t, err)
	require.Len(t, list, 2)
}
