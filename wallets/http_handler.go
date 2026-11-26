package wallets

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/google/uuid"
)

type walletReader interface {
	GetBalance(ctx context.Context, walletID string) (Wallet, error)
}

type walletWriter interface {
	Deposit(ctx context.Context, walletID string, amount int64) (Wallet, error)
	Withdrawal(ctx context.Context, walletID string, amount int64) (Wallet, error)
}

func getWalletHandler(reader walletReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		walletID, err := normalizeWalletID(r.PathValue("walletId"))
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(errorResponse{Code: "invalid_request", Message: "Invalid request"})
			return
		}

		result, err := reader.GetBalance(r.Context(), walletID)

		if err != nil {
			if errors.Is(err, ErrWalletNotFound) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotFound)
				json.NewEncoder(w).Encode(errorResponse{Code: "wallet_not_found", Message: "Wallet not found"})
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(errorResponse{Code: "internal_error", Message: "Internal server error"})
			return
		}

		wallet := WalletResponse{
			WalletID: result.WalletID,
			Balance:  balanceTransformation(result.Balance),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(wallet)
	}
}

func decodeWalletRequest(body io.Reader) (WalletRequest, error) {
	var walletRequest WalletRequest
	if err := json.NewDecoder(body).Decode(&walletRequest); err != nil {
		return WalletRequest{}, err
	}

	return walletRequest, nil
}

func balanceTransformation(balance int64) string {
	balanceInteger := balance / 100
	balanceRemainder := balance % 100
	return fmt.Sprintf("%d.%02d", balanceInteger, balanceRemainder)
}

func postWalletHandler(writer walletWriter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		walletRequest, err := decodeWalletRequest(r.Body)
		if err != nil || !OperationType.IsValid(walletRequest.OperationType) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(errorResponse{Code: "invalid_request", Message: "Invalid request"})
			return
		}
		walletID, err := normalizeWalletID(walletRequest.WalletID)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(errorResponse{Code: "invalid_request", Message: "Invalid request"})
			return
		}
		amount, err := parseAmount(walletRequest.Amount)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(errorResponse{Code: "invalid_request", Message: "Invalid request"})
			return
		}

		var walletResponse Wallet
		switch walletRequest.OperationType {
		case OperationDeposit:
			walletResponse, err = writer.Deposit(r.Context(), walletID, amount)
		case OperationWithdraw:
			walletResponse, err = writer.Withdrawal(r.Context(), walletID, amount)
		}
		if err != nil {
			if errors.Is(err, ErrWalletNotFound) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotFound)
				json.NewEncoder(w).Encode(errorResponse{Code: "wallet_not_found", Message: "Wallet not found"})
				return
			}
			if errors.Is(err, ErrInsufficientFunds) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusConflict)
				json.NewEncoder(w).Encode(errorResponse{Code: "insufficient_funds", Message: "Insufficient funds"})
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(errorResponse{Code: "internal_error", Message: "Internal server error"})
			return
		}

		wallet := WalletResponse{
			WalletID: walletResponse.WalletID,
			Balance:  balanceTransformation(walletResponse.Balance),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(wallet)
	}
}

func normalizeWalletID(raw string) (string, error) {
	if err := uuid.Validate(raw); err != nil {
		return "", err
	}

	id, err := uuid.Parse(raw)
	if err != nil {
		return "", err
	}

	return id.String(), nil
}
