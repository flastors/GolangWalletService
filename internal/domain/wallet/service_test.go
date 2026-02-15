package wallet

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestUpdateBalanceDepositSuccessfully(t *testing.T) {
	repo := new(MockWalletRepository)
	service := NewShardedWalletService(repo)
	walletID := uuid.New()
	repo.On("UpdateBalance", mock.Anything, walletID, 100, false).Return(nil)

	err := service.UpdateBalance(context.Background(), walletID, 100, false, time.Now().Unix())

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestUpdateBalanceWithdrawSuccessfully(t *testing.T) {
	ctx := context.Background()
	repo := new(MockWalletRepository)
	service := NewShardedWalletService(repo)
	walletID := uuid.New()
	repo.On("FindByID", mock.Anything, walletID).Return(&Wallet{ID: walletID, Balance: 100}, nil)
	repo.On("UpdateBalance", mock.Anything, walletID, 50, true).Return(nil)

	err := service.UpdateBalance(ctx, walletID, 50, true, time.Now().Unix())

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestUpdateBalanceFailsWhenInsufficientFunds(t *testing.T) {
	ctx := context.Background()
	repo := new(MockWalletRepository)
	service := NewShardedWalletService(repo)
	walletID := uuid.New()
	repo.On("FindByID", mock.Anything, walletID).Return(&Wallet{ID: walletID, Balance: 30}, nil)

	err := service.UpdateBalance(ctx, walletID, 50, true, time.Now().Unix())

	assert.ErrorIs(t, err, ErrInsufficientFunds)
	repo.AssertExpectations(t)
}

func TestUpdateBalanceFailsWhenWalletNotFound(t *testing.T) {
	ctx := context.Background()
	repo := new(MockWalletRepository)
	service := NewShardedWalletService(repo)
	walletID := uuid.New()
	repo.On("FindByID", mock.Anything, walletID).Return(&Wallet{}, ErrWalletNotFound)

	err := service.UpdateBalance(ctx, walletID, 50, true, time.Now().Unix())

	assert.ErrorIs(t, err, ErrWalletNotFound)
	repo.AssertExpectations(t)
}

func TestUpdateBalanceFailsWhenRepositoryReturnsError(t *testing.T) {
	repo := new(MockWalletRepository)
	service := NewShardedWalletService(repo)
	walletID := uuid.New()
	repo.On("UpdateBalance", mock.Anything, walletID, 100, false).Return(errors.New("repository error"))

	err := service.UpdateBalance(context.Background(), walletID, 100, false, time.Now().Unix())

	assert.Error(t, err)
	repo.AssertExpectations(t)
}

func TestUpdateBalanceFailsWhenContextIsCancelled(t *testing.T) {
	repo := new(MockWalletRepository)
	service := NewShardedWalletService(repo)
	walletID := uuid.New()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := service.UpdateBalance(ctx, walletID, 100, false, time.Now().Unix())

	assert.ErrorIs(t, err, context.Canceled)
}

func TestStopServiceSuccessfully(t *testing.T) {
	repo := new(MockWalletRepository)
	service := NewShardedWalletService(repo)

	err := service.Stop(2 * time.Second)

	assert.NoError(t, err)
}
