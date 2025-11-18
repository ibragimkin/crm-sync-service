package service_test

import (
	"context"
	"errors"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service/account"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestService_CreateAccount(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockAccRepo := NewMockAccountRepository(ctrl)

	svc := account.NewService(mockAccRepo, nil)

	acc := &domain.Account{ID: "1"}

	mockAccRepo.EXPECT().
		Create(gomock.Any(), acc).
		Return(nil)

	err := svc.CreateAccount(context.Background(), acc)
	require.NoError(t, err)
}

func TestService_CreateAccount_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAccRepo := NewMockAccountRepository(ctrl)

	svc := account.NewService(mockAccRepo, nil)

	acc := &domain.Account{ID: "1"}

	mockAccRepo.EXPECT().
		Create(gomock.Any(), acc).
		Return(errors.New("db error"))

	err := svc.CreateAccount(context.Background(), acc)
	require.Error(t, err)
	require.Contains(t, err.Error(), "error creating account")
}

func TestService_GetAccount(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAccRepo := NewMockAccountRepository(ctrl)

	svc := account.NewService(mockAccRepo, nil)

	expected := &domain.Account{ID: "123"}

	mockAccRepo.EXPECT().
		Get(gomock.Any(), "123").
		Return(expected, nil)

	result, err := svc.GetAccount(context.Background(), &domain.Account{ID: "123"})
	require.NoError(t, err)
	require.Equal(t, expected, result)
}

func TestService_GetAccount_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAccRepo := NewMockAccountRepository(ctrl)

	svc := account.NewService(mockAccRepo, nil)

	mockAccRepo.EXPECT().
		Get(gomock.Any(), "123").
		Return(nil, errors.New("not found"))

	result, err := svc.GetAccount(context.Background(), &domain.Account{ID: "123"})
	require.Nil(t, result)
	require.Error(t, err)
	require.Contains(t, err.Error(), "error getting account")
}

func TestService_UpdateAccount(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAccRepo := NewMockAccountRepository(ctrl)

	svc := account.NewService(mockAccRepo, nil)

	acc := &domain.Account{ID: "1"}

	mockAccRepo.EXPECT().
		Update(gomock.Any(), acc).
		Return(nil)

	require.NoError(t, svc.UpdateAccount(context.Background(), acc))
}

func TestService_UpdateAccount_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAccRepo := NewMockAccountRepository(ctrl)

	svc := account.NewService(mockAccRepo, nil)

	acc := &domain.Account{ID: "1"}

	mockAccRepo.EXPECT().
		Update(gomock.Any(), acc).
		Return(errors.New("db error"))

	err := svc.UpdateAccount(context.Background(), acc)
	require.Error(t, err)
	require.Contains(t, err.Error(), "error updating account")
}

func TestService_GetAllAccounts(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAccRepo := NewMockAccountRepository(ctrl)

	svc := account.NewService(mockAccRepo, nil)

	expected := []domain.Account{
		{ID: "1"},
		{ID: "2"},
	}

	mockAccRepo.EXPECT().
		GetAll(gomock.Any()).
		Return(expected, nil)

	accounts, err := svc.GetAllAccounts(context.Background())
	require.NoError(t, err)
	require.Equal(t, expected, accounts)
}

func TestService_GetAllAccounts_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAccRepo := NewMockAccountRepository(ctrl)

	svc := account.NewService(mockAccRepo, nil)

	mockAccRepo.EXPECT().
		GetAll(gomock.Any()).
		Return(nil, errors.New("db err"))

	accounts, err := svc.GetAllAccounts(context.Background())
	require.Nil(t, accounts)
	require.Error(t, err)
	require.Contains(t, err.Error(), "error getting all accounts")
}

func TestService_DeleteAccount_NoIntegrations(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAccRepo := NewMockAccountRepository(ctrl)
	mockIntegrRepo := NewMockIntegrationRepository(ctrl)

	svc := account.NewService(mockAccRepo, mockIntegrRepo)

	acc := &domain.Account{ID: "1"}

	mockIntegrRepo.EXPECT().
		GetByAccountId(gomock.Any(), "1").
		Return(nil, errors.New("not found"))

	mockAccRepo.EXPECT().
		Delete(gomock.Any(), "1").
		Return(nil)

	err := svc.DeleteAccount(context.Background(), acc)
	require.NoError(t, err)
}

func TestService_DeleteAccount_WithIntegrations(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAccRepo := NewMockAccountRepository(ctrl)
	mockIntegrRepo := NewMockIntegrationRepository(ctrl)

	svc := account.NewService(mockAccRepo, mockIntegrRepo)

	acc := &domain.Account{ID: "1"}

	integrations := []domain.Integration{
		{ID: "i1", AccountID: "1"},
		{ID: "i2", AccountID: "1"},
	}

	mockIntegrRepo.EXPECT().
		GetByAccountId(gomock.Any(), "1").
		Return(integrations, nil)

	mockIntegrRepo.EXPECT().
		Delete(gomock.Any(), "i1").
		Return(nil)

	mockIntegrRepo.EXPECT().
		Delete(gomock.Any(), "i2").
		Return(nil)

	mockAccRepo.EXPECT().
		Delete(gomock.Any(), "1").
		Return(nil)

	err := svc.DeleteAccount(context.Background(), acc)
	require.NoError(t, err)
}

func TestService_DeleteAccount_AccountDeleteError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAccRepo := NewMockAccountRepository(ctrl)
	mockIntegrRepo := NewMockIntegrationRepository(ctrl)

	svc := account.NewService(mockAccRepo, mockIntegrRepo)

	acc := &domain.Account{ID: "1"}

	mockIntegrRepo.EXPECT().
		GetByAccountId(gomock.Any(), "1").
		Return(nil, errors.New("no rows"))

	mockAccRepo.EXPECT().
		Delete(gomock.Any(), "1").
		Return(errors.New("db err"))

	err := svc.DeleteAccount(context.Background(), acc)
	require.Error(t, err)
	require.Contains(t, err.Error(), "error deleting account")
}
