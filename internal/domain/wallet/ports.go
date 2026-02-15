package wallet

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

var (
	ErrWalletNotFound       error = errors.New("wallet not found")
	ErrCreateWalletFailed   error = errors.New("failed to create wallet")
	ErrInvalidWalletID      error = errors.New("invalid wallet ID")
	ErrInvalidOperationType error = errors.New("invalid operation type")
	ErrInsufficientFunds    error = errors.New("insufficient funds")
)

const OPERATION_TYPE_DEPOSIT = "DEPOSIT"
const OPERATION_TYPE_WITHDRAW = "WITHDRAW"

type WalletRepository interface {
	Create(ctx context.Context) (*Wallet, error)
	FindByID(ctx context.Context, walletID uuid.UUID) (*Wallet, error)
	UpdateBalance(ctx context.Context, walletID uuid.UUID, amount int, isNegative bool) error
	Delete(ctx context.Context, walletID uuid.UUID) error
}
