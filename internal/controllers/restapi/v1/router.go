package v1

import (
	"WalletService/internal/controllers/restapi/ports"

	"github.com/go-chi/chi/v5"
)

type RouterV1 struct {
	WalletUsecase ports.WalletUsecase
}

func NewRouterV1(walletUsecase ports.WalletUsecase) *RouterV1 {
	return &RouterV1{
		WalletUsecase: walletUsecase,
	}
}

func (r *RouterV1) RegisterRoutes(router chi.Router) {
	router.Route("/v1", func(router chi.Router) {
		chatHandler := NewChatHandler(r.WalletUsecase)
		chatHandler.RegisterRoutes(router)
	})
}
