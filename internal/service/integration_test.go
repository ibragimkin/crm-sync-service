package service_test

import (
	"context"
	"errors"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/domain"
	"git.amocrm.ru/ibrkindarov/go-dev-school/account-service/internal/service/integration"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestService_CreateIntegration_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockInt := NewMockIntegrationRepository(ctrl)
	mockAcc := NewMockAccountRepository(ctrl)

	s := integration.NewService(mockInt, mockAcc)

	integ := &domain.Integration{ID: "i1", AccountID: "a1"}

	mockAcc.EXPECT().
		Get(gomock.Any(), "a1").
		Return(&domain.Account{ID: "a1"}, nil)

	mockInt.EXPECT().
		Get(gomock.Any(), "i1").
		Return(nil, errors.New("not found"))

	mockInt.EXPECT().
		Create(gomock.Any(), integ).
		Return(nil)

	err := s.CreateIntegration(context.Background(), integ)
	require.NoError(t, err)
}

func TestService_CreateIntegration_AccountNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockInt := NewMockIntegrationRepository(ctrl)
	mockAcc := NewMockAccountRepository(ctrl)

	s := integration.NewService(mockInt, mockAcc)

	integ := &domain.Integration{ID: "i1", AccountID: "a1"}

	mockAcc.EXPECT().
		Get(gomock.Any(), "a1").
		Return(nil, errors.New("no acc"))

	err := s.CreateIntegration(context.Background(), integ)
	require.Error(t, err)
}

func TestService_CreateIntegration_AlreadyExists(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockInt := NewMockIntegrationRepository(ctrl)
	mockAcc := NewMockAccountRepository(ctrl)

	s := integration.NewService(mockInt, mockAcc)

	integ := &domain.Integration{ID: "i1", AccountID: "a1"}

	mockAcc.EXPECT().
		Get(gomock.Any(), "a1").
		Return(&domain.Account{ID: "a1"}, nil)

	mockInt.EXPECT().
		Get(gomock.Any(), "i1").
		Return(&domain.Integration{ID: "i1"}, nil)

	err := s.CreateIntegration(context.Background(), integ)
	require.Error(t, err)
}

func TestService_CreateIntegration_RepoCreateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockInt := NewMockIntegrationRepository(ctrl)
	mockAcc := NewMockAccountRepository(ctrl)

	s := integration.NewService(mockInt, mockAcc)

	integ := &domain.Integration{ID: "i1", AccountID: "a1"}

	mockAcc.EXPECT().
		Get(gomock.Any(), "a1").
		Return(&domain.Account{ID: "a1"}, nil)

	mockInt.EXPECT().
		Get(gomock.Any(), "i1").
		Return(nil, errors.New("not found"))

	mockInt.EXPECT().
		Create(gomock.Any(), integ).
		Return(errors.New("err"))

	err := s.CreateIntegration(context.Background(), integ)
	require.Error(t, err)
}

func TestService_DeleteIntegration(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockInt := NewMockIntegrationRepository(ctrl)
	mockAcc := NewMockAccountRepository(ctrl)

	s := integration.NewService(mockInt, mockAcc)

	mockInt.EXPECT().
		Delete(gomock.Any(), "i1").
		Return(nil)

	err := s.DeleteIntegration(context.Background(), "i1")
	require.NoError(t, err)
}

func TestService_DeleteIntegration_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockInt := NewMockIntegrationRepository(ctrl)
	mockAcc := NewMockAccountRepository(ctrl)

	s := integration.NewService(mockInt, mockAcc)

	mockInt.EXPECT().
		Delete(gomock.Any(), "i1").
		Return(errors.New("x"))

	err := s.DeleteIntegration(context.Background(), "i1")
	require.Error(t, err)
}

func TestService_GetIntegration(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockInt := NewMockIntegrationRepository(ctrl)
	mockAcc := NewMockAccountRepository(ctrl)

	s := integration.NewService(mockInt, mockAcc)

	expected := &domain.Integration{ID: "i1"}

	mockInt.EXPECT().
		Get(gomock.Any(), "i1").
		Return(expected, nil)

	res, err := s.GetIntegration(context.Background(), "i1")
	require.NoError(t, err)
	require.Equal(t, expected, res)
}

func TestService_GetIntegration_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockInt := NewMockIntegrationRepository(ctrl)
	mockAcc := NewMockAccountRepository(ctrl)

	s := integration.NewService(mockInt, mockAcc)

	mockInt.EXPECT().
		Get(gomock.Any(), "i1").
		Return(nil, errors.New("db"))

	res, err := s.GetIntegration(context.Background(), "i1")
	require.Nil(t, res)
	require.Error(t, err)
}

func TestService_UpdateIntegration_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockInt := NewMockIntegrationRepository(ctrl)
	mockAcc := NewMockAccountRepository(ctrl)

	s := integration.NewService(mockInt, mockAcc)

	integ := &domain.Integration{ID: "i1", AccountID: "a1"}

	mockInt.EXPECT().
		Get(gomock.Any(), "i1").
		Return(integ, nil)

	mockAcc.EXPECT().
		Get(gomock.Any(), "a1").
		Return(&domain.Account{ID: "a1"}, nil)

	mockInt.EXPECT().
		Update(gomock.Any(), integ).
		Return(nil)

	err := s.UpdateIntegration(context.Background(), integ)
	require.NoError(t, err)
}

func TestService_UpdateIntegration_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockInt := NewMockIntegrationRepository(ctrl)
	mockAcc := NewMockAccountRepository(ctrl)

	s := integration.NewService(mockInt, mockAcc)

	integ := &domain.Integration{ID: "i1", AccountID: "a1"}

	mockInt.EXPECT().
		Get(gomock.Any(), "i1").
		Return(nil, errors.New("x"))

	err := s.UpdateIntegration(context.Background(), integ)
	require.Error(t, err)
}

func TestService_UpdateIntegration_AccountNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockInt := NewMockIntegrationRepository(ctrl)
	mockAcc := NewMockAccountRepository(ctrl)

	s := integration.NewService(mockInt, mockAcc)

	integ := &domain.Integration{ID: "i1", AccountID: "a1"}

	mockInt.EXPECT().
		Get(gomock.Any(), "i1").
		Return(integ, nil)

	mockAcc.EXPECT().
		Get(gomock.Any(), "a1").
		Return(nil, errors.New("no"))

	err := s.UpdateIntegration(context.Background(), integ)
	require.Error(t, err)
}

func TestService_UpdateIntegration_UpdateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockInt := NewMockIntegrationRepository(ctrl)
	mockAcc := NewMockAccountRepository(ctrl)

	s := integration.NewService(mockInt, mockAcc)

	integ := &domain.Integration{ID: "i1", AccountID: "a1"}

	mockInt.EXPECT().
		Get(gomock.Any(), "i1").
		Return(integ, nil)

	mockAcc.EXPECT().
		Get(gomock.Any(), "a1").
		Return(&domain.Account{ID: "a1"}, nil)

	mockInt.EXPECT().
		Update(gomock.Any(), integ).
		Return(errors.New("err"))

	err := s.UpdateIntegration(context.Background(), integ)
	require.Error(t, err)
}

func TestService_GetByAccountId(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockInt := NewMockIntegrationRepository(ctrl)
	mockAcc := NewMockAccountRepository(ctrl)

	s := integration.NewService(mockInt, mockAcc)

	integrations := []domain.Integration{
		{ID: "i1"},
		{ID: "i2"},
	}

	mockInt.EXPECT().
		GetByAccountId(gomock.Any(), "a1").
		Return(integrations, nil)

	res, err := s.GetByAccountId(context.Background(), "a1")
	require.NoError(t, err)
	require.Equal(t, integrations, res)
}

func TestService_GetByAccountId_Empty(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockInt := NewMockIntegrationRepository(ctrl)
	mockAcc := NewMockAccountRepository(ctrl)

	s := integration.NewService(mockInt, mockAcc)

	mockInt.EXPECT().
		GetByAccountId(gomock.Any(), "a1").
		Return([]domain.Integration{}, nil)

	res, err := s.GetByAccountId(context.Background(), "a1")
	require.Nil(t, res)
	require.Error(t, err)
}

func TestService_GetByAccountId_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockInt := NewMockIntegrationRepository(ctrl)
	mockAcc := NewMockAccountRepository(ctrl)

	s := integration.NewService(mockInt, mockAcc)

	mockInt.EXPECT().
		GetByAccountId(gomock.Any(), "a1").
		Return(nil, errors.New("db"))

	res, err := s.GetByAccountId(context.Background(), "a1")
	require.Nil(t, res)
	require.Error(t, err)
}
