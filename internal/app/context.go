package app

import (
	psqlWalletRepo "WalletService/internal/adapters/WalletRepository/postgresql"
	"WalletService/internal/config"
	"WalletService/internal/controllers/restapi"
	"WalletService/internal/domain/wallet"
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Context struct {
}

func NewContext() *Context {
	return &Context{}
}

func (c *Context) Run() error {
	cfg := config.Get()
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.DBName,
		cfg.Database.SSLMode,
	)
	migrationErr := RunPostgresMigrations(dsn)
	if migrationErr != nil {
		return migrationErr
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}
	walletRepo := psqlWalletRepo.NewRepository(db)
	walletUsecase := wallet.NewWalletUsecase(walletRepo)
	usecases := restapi.Usecases{
		WalletUsecase: walletUsecase,
	}
	restapiServer := restapi.NewServer(usecases, cfg.Server.RestAPI)
	return restapiServer.Start()
}
