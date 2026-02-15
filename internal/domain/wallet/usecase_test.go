package wallet

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockWalletRepository struct {
	mock.Mock
}

func (m *MockWalletRepository) Create(ctx context.Context) (*Wallet, error) {
	args := m.Called(ctx)
	return args.Get(0).(*Wallet), args.Error(1)
}

func (m *MockWalletRepository) FindByID(ctx context.Context, walletID uuid.UUID) (*Wallet, error) {
	args := m.Called(ctx, walletID)
	return args.Get(0).(*Wallet), args.Error(1)
}

func (m *MockWalletRepository) Delete(ctx context.Context, walletID uuid.UUID) error {
	args := m.Called(ctx, walletID)
	return args.Error(0)
}

func (m *MockWalletRepository) UpdateBalance(ctx context.Context, walletID uuid.UUID, amount int, isNegative bool) error {
	args := m.Called(ctx, walletID, amount, isNegative)
	return args.Error(0)
}

type MockShardedWalletService struct {
	mock.Mock
}

func (m *MockShardedWalletService) UpdateBalance(ctx context.Context, walletID uuid.UUID, amount int, isNegative bool, timestamp int64) error {
	args := m.Called(ctx, walletID, amount, isNegative, timestamp)
	return args.Error(0)
}

func TestCreateWalletSuccessfully(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockWalletRepository)
	testID, _ := uuid.Parse("123e4567-e89b-12d3-a456-426614174000")
	mockRepo.On("Create", ctx).Return(&Wallet{ID: testID, Balance: 0}, nil)

	usecase := NewWalletUsecase(mockRepo)
	wallet, err := usecase.CreateWallet(ctx)

	assert.NoError(t, err)
	assert.NotNil(t, wallet)
	assert.Equal(t, testID, wallet.ID)
	mockRepo.AssertExpectations(t)
}

func TestCreateWalletFailed(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockWalletRepository)
	mockRepo.On("Create", ctx).Return(&Wallet{}, assert.AnError)

	usecase := NewWalletUsecase(mockRepo)
	wallet, err := usecase.CreateWallet(ctx)
	assert.ErrorIs(t, err, ErrCreateWalletFailed)
	assert.Nil(t, wallet)
	mockRepo.AssertExpectations(t)
}

func TestGetWalletSuccessfully(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockWalletRepository)
	walletID := uuid.New()
	mockRepo.On("FindByID", ctx, walletID).Return(&Wallet{ID: walletID, Balance: 100}, nil)

	usecase := NewWalletUsecase(mockRepo)
	wallet, err := usecase.GetWallet(ctx, walletID.String())

	assert.NoError(t, err)
	assert.NotNil(t, wallet)
	assert.Equal(t, walletID, wallet.ID)
	mockRepo.AssertExpectations(t)
}

func TestGetWalletInvalidUUID(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockWalletRepository)

	usecase := NewWalletUsecase(mockRepo)
	wallet, err := usecase.GetWallet(ctx, "invalid-uuid")

	assert.ErrorIs(t, err, ErrInvalidWalletID)
	assert.Nil(t, wallet)
	mockRepo.AssertNotCalled(t, "FindByID", ctx, mock.Anything)
}

func TestGetWalletNotFound(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockWalletRepository)
	walletID := uuid.New()
	mockRepo.On("FindByID", ctx, walletID).Return(&Wallet{}, ErrWalletNotFound)

	usecase := NewWalletUsecase(mockRepo)
	wallet, err := usecase.GetWallet(ctx, walletID.String())

	assert.ErrorIs(t, err, ErrWalletNotFound)
	assert.Nil(t, wallet)
	mockRepo.AssertExpectations(t)
}

func TestDeleteWalletSuccessfully(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockWalletRepository)
	walletID := uuid.New()
	mockRepo.On("Delete", ctx, walletID).Return(nil)

	usecase := NewWalletUsecase(mockRepo)
	err := usecase.DeleteWallet(ctx, walletID.String())

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestDeleteWalletInvalidUUID(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockWalletRepository)

	usecase := NewWalletUsecase(mockRepo)
	err := usecase.DeleteWallet(ctx, "invalid-uuid")

	assert.ErrorIs(t, err, ErrInvalidWalletID)
	mockRepo.AssertNotCalled(t, "Delete", ctx, mock.Anything)
}

func TestDeleteWalletFailed(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockWalletRepository)
	walletID := uuid.New()
	mockRepo.On("Delete", ctx, walletID).Return(assert.AnError)

	usecase := NewWalletUsecase(mockRepo)
	err := usecase.DeleteWallet(ctx, walletID.String())

	assert.Error(t, err)
	mockRepo.AssertExpectations(t)
}

func TestUpdateWalletBalanceInvalidUUID(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockWalletRepository)
	mockService := new(MockShardedWalletService)

	usecase := &walletUsecase{WalletRepo: mockRepo, service: mockService}
	err := usecase.UpdateWalletBalance(ctx, "invalid-uuid", 50, OPERATION_TYPE_DEPOSIT, 1234567890)

	assert.ErrorIs(t, err, ErrInvalidWalletID)
	mockService.AssertNotCalled(t, "UpdateBalance", ctx, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestUpdateWalletBalanceDepositSuccessfully(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockWalletRepository)
	mockService := new(MockShardedWalletService)
	walletID := uuid.New()
	mockService.On("UpdateBalance", ctx, walletID, 50, false, mock.Anything).Return(nil)

	usecase := &walletUsecase{WalletRepo: mockRepo, service: mockService}
	err := usecase.UpdateWalletBalance(ctx, walletID.String(), 50, OPERATION_TYPE_DEPOSIT, 1234567890)

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
	mockService.AssertExpectations(t)
}

func TestUpdateWalletBalanceFailed(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockWalletRepository)
	mockService := new(MockShardedWalletService)
	walletID := uuid.New()
	mockService.On("UpdateBalance", ctx, walletID, 50, true, mock.Anything).Return(assert.AnError)
	usecase := &walletUsecase{mockRepo, mockService}
	err := usecase.UpdateWalletBalance(ctx, walletID.String(), 50, OPERATION_TYPE_WITHDRAW, 1234567890)

	assert.Error(t, err)
	mockRepo.AssertExpectations(t)
}

func TestUpdateWalletBalanceInvalidOperationType(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(MockWalletRepository)
	walletID := uuid.New()

	usecase := NewWalletUsecase(mockRepo)
	err := usecase.UpdateWalletBalance(ctx, walletID.String(), 50, "INVALID_OPERATION", 1234567890)

	assert.ErrorIs(t, err, ErrInvalidOperationType)
	mockRepo.AssertNotCalled(t, "FindByID", ctx, mock.Anything)
}
