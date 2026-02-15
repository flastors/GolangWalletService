package ports

import (
	"WalletService/internal/domain/wallet"
	"context"
)

type WalletUsecase interface {
	CreateWallet(ctx context.Context) (*wallet.Wallet, error)
	GetWallet(ctx context.Context, walletID string) (*wallet.Wallet, error)
	UpdateWalletBalance(ctx context.Context, walletID string, amount int, operationType string, timestamp int64) error
	DeleteWallet(ctx context.Context, walletID string) error
}
