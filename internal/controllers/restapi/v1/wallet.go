package v1

import (
	"WalletService/internal/controllers/restapi/ports"
	"WalletService/internal/domain/wallet"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

type WalletHandler struct {
	usecase ports.WalletUsecase
}

func NewChatHandler(usecase ports.WalletUsecase) *WalletHandler {
	return &WalletHandler{
		usecase: usecase,
	}
}

func (h *WalletHandler) RegisterRoutes(r chi.Router) {
	r.Post("/wallet", h.UpdateWalletBalance)
	r.Route("/wallets", func(r chi.Router) {
		r.Get("/{id}", h.GetWalletBalance)
		r.Post("/", h.CreateWallet)
		r.Delete("/{id}", h.DeleteWallet)
	})
}

type CreateWalletResponse struct {
	ID        string    `json:"id"`
	Balance   int       `json:"balance"`
	CreatedAt time.Time `json:"createdAt"`
}

func (h *WalletHandler) CreateWallet(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	wallet, err := h.usecase.CreateWallet(ctx)
	if err != nil {
		log.Println(err.Error())
		http.Error(w, "Failed to create wallet", http.StatusInternalServerError)
		return
	}
	res := &CreateWalletResponse{
		ID:        wallet.ID.String(),
		Balance:   wallet.Balance,
		CreatedAt: wallet.CreatedAt,
	}
	jsonBytes, err := json.Marshal(res)
	if err != nil {
		log.Println(err.Error())
		http.Error(w, "Failed to marshal wallet", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, err = w.Write(jsonBytes)
	if err != nil {
		log.Println(err.Error())
		http.Error(w, "Failed to write response", http.StatusInternalServerError)
		return
	}
}

type GetWalletResponse struct {
	ID        string    `json:"id"`
	Balance   int       `json:"balance"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (h *WalletHandler) GetWalletBalance(w http.ResponseWriter, req *http.Request) {
	walletID := chi.URLParam(req, "id")
	ctx := req.Context()
	wal, err := h.usecase.GetWallet(ctx, walletID)
	if err != nil {
		if errors.Is(err, wallet.ErrWalletNotFound) {
			http.Error(w, "Wallet not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, wallet.ErrInvalidWalletID) {
			http.Error(w, "Invalid wallet ID", http.StatusBadRequest)
			return
		}
		log.Println(err.Error())
		http.Error(w, "Failed to get wallet", http.StatusInternalServerError)
		return
	}
	res := &GetWalletResponse{
		ID:        wal.ID.String(),
		Balance:   wal.Balance,
		CreatedAt: wal.CreatedAt,
		UpdatedAt: wal.UpdatedAt,
	}
	jsonBytes, err := json.Marshal(res)
	if err != nil {
		log.Println(err.Error())
		http.Error(w, "Failed to marshal wallet", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, err = w.Write(jsonBytes)
	if err != nil {
		log.Println(err.Error())
		http.Error(w, "Failed to write response", http.StatusInternalServerError)
		return
	}
}

func (h *WalletHandler) DeleteWallet(w http.ResponseWriter, req *http.Request) {
	walletID := chi.URLParam(req, "id")
	ctx := req.Context()
	if err := h.usecase.DeleteWallet(ctx, walletID); err != nil {
		log.Println(err.Error())
		if errors.Is(err, wallet.ErrInvalidWalletID) {
			http.Error(w, "Invalid wallet ID", http.StatusBadRequest)
			return
		}
		if errors.Is(err, wallet.ErrWalletNotFound) {
			http.Error(w, "Wallet not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete chat", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type UpdateWalletBalanceRequest struct {
	WalletID      string `json:"walletId"`
	Amount        int    `json:"amount"`
	OperationType string `json:"operationType"`
}

func (h *WalletHandler) UpdateWalletBalance(w http.ResponseWriter, req *http.Request) {
	timestamp := time.Now().Unix()
	var updateReq UpdateWalletBalanceRequest
	if err := json.NewDecoder(req.Body).Decode(&updateReq); err != nil {
		log.Println(err.Error())
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	ctx := req.Context()
	if err := h.usecase.UpdateWalletBalance(ctx, updateReq.WalletID, updateReq.Amount, updateReq.OperationType, timestamp); err != nil {
		log.Println(err.Error())
		if errors.Is(err, wallet.ErrInvalidWalletID) {
			http.Error(w, "Invalid wallet ID", http.StatusBadRequest)
			return
		}
		if errors.Is(err, wallet.ErrInvalidOperationType) {
			http.Error(w, "Invalid operation type", http.StatusBadRequest)
			return
		}
		if errors.Is(err, wallet.ErrWalletNotFound) {
			http.Error(w, "Wallet not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to update wallet balance", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)

}
