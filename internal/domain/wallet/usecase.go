package wallet

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

type walletUsecase struct {
	WalletRepo WalletRepository
	service    ShardedWalletService
}

func NewWalletUsecase(walletRepo WalletRepository) *walletUsecase {
	shardeWalletService := NewShardedWalletService(walletRepo)
	return &walletUsecase{
		WalletRepo: walletRepo,
		service:    shardeWalletService,
	}
}

// Бизнес-логика создания кошелька
func (u *walletUsecase) CreateWallet(ctx context.Context) (*Wallet, error) {
	wallet, err := u.WalletRepo.Create(ctx)
	if err != nil {
		return nil, errors.Join(ErrCreateWalletFailed, err)
	}
	return wallet, nil
}

// Бизнес-логика получения кошелька
func (u *walletUsecase) GetWallet(ctx context.Context, walletID string) (*Wallet, error) {
	parsedID, err := validateUUID(walletID)
	if err != nil {
		return nil, err
	}
	wallet, err := u.WalletRepo.FindByID(ctx, parsedID)
	if err != nil {
		return nil, err
	}

	return wallet, nil
}

// Бизнес-логика удаления кошелька
func (u *walletUsecase) DeleteWallet(ctx context.Context, walletID string) error {
	parsedID, err := validateUUID(walletID)
	if err != nil {
		return err
	}
	if err := u.WalletRepo.Delete(ctx, parsedID); err != nil {
		return err
	}
	return nil
}

// Бизнес-логика обновления баланса кошелька
func (u *walletUsecase) UpdateWalletBalance(ctx context.Context, walletID string, amount int, operationType string, timestamp int64) error {
	parsedID, err := validateUUID(walletID)
	if err != nil {
		return err
	}

	if operationType != OPERATION_TYPE_DEPOSIT && operationType != OPERATION_TYPE_WITHDRAW {
		return ErrInvalidOperationType
	}
	isNegative := operationType == OPERATION_TYPE_WITHDRAW
	if err := u.service.UpdateBalance(ctx, parsedID, amount, isNegative, timestamp); err != nil {
		return err
	}

	return nil
}

func validateUUID(id string) (uuid.UUID, error) {
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return uuid.Nil, errors.Join(ErrInvalidWalletID, err)
	}
	return parsedID, nil
}
