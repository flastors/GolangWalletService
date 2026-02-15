package postgresql

import (
	"WalletService/internal/domain/wallet"
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// walletModel — GORM-модель для таблицы wallets
type walletModel struct {
	ID        uuid.UUID `gorm:"primaryKey;autoIncrement" json:"id"`
	Balance   int       `gorm:"type:int;not null" json:"balance"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (walletModel) TableName() string {
	return "wallets"
}

// walletRepository реализует domain/wallet.WalletRepository
type walletRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *walletRepository {
	sqlDB, err := db.DB()
	if err != nil {
		panic(fmt.Sprintf("failed to get sql.DB from gorm.DB: %v", err))
	}
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetMaxIdleConns(20)
	sqlDB.SetConnMaxLifetime(time.Hour)
	return &walletRepository{db: db}
}

func (r *walletRepository) Create(ctx context.Context) (*wallet.Wallet, error) {
	model := &walletModel{
		Balance: 0,
	}
	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).First(model, model.ID).Error; err != nil {
		return nil, err
	}
	return &wallet.Wallet{
		ID:        model.ID,
		Balance:   model.Balance,
		CreatedAt: model.CreatedAt,
		UpdatedAt: model.UpdatedAt,
	}, nil

}

func (r *walletRepository) FindByID(ctx context.Context, walletID uuid.UUID) (*wallet.Wallet, error) {
	var model walletModel
	if err := r.db.WithContext(ctx).First(&model, walletID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, wallet.ErrWalletNotFound
		}
		return nil, err
	}
	return &wallet.Wallet{
		ID:        model.ID,
		Balance:   model.Balance,
		CreatedAt: model.CreatedAt,
		UpdatedAt: model.UpdatedAt,
	}, nil
}

func (r *walletRepository) Delete(ctx context.Context, walletID uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&walletModel{}, walletID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return wallet.ErrWalletNotFound
	}
	return nil
}

func (r *walletRepository) UpdateBalance(ctx context.Context, walletID uuid.UUID, amount int, isNegative bool) error {
	operand := "+"
	if isNegative {
		operand = "-"
	}

	res := r.db.WithContext(ctx).Model(&walletModel{}).
		Where("id = ?", walletID).
		Update("balance", gorm.Expr("balance "+operand+" ?", amount))

	if res.Error != nil {
		return res.Error
	}

	if res.RowsAffected == 0 {
		return wallet.ErrWalletNotFound
	}

	return nil
}
