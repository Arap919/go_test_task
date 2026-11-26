package wallets

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type stubWalletReader struct {
	walletID string
	err      error
}

func (s *stubWalletReader) GetBalance(ctx context.Context, walletID string) (Wallet, error) {
	s.walletID = walletID
	if s.err != nil {
		return Wallet{}, s.err
	}
	return Wallet{WalletID: walletID, Balance: 25050}, nil
}

func TestGetWalletHandler(t *testing.T) {
	stub := stubWalletReader{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/wallets/{walletId}", getWalletHandler(&stub))

	walletID := "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11"

	req := httptest.NewRequest(http.MethodGet, "/api/v1/wallets/"+walletID, nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if stub.walletID != walletID {
		t.Errorf("Expected stub wallet ID is %q, got %q", walletID, stub.walletID)
	}
	want := "250.50"
	var walletResponse WalletResponse
	if contentType := rec.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("Expected application/json content type, got %q", contentType)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &walletResponse); err != nil {
		t.Fatalf("Unmarshall json error: %v", err)
	}
	if walletResponse.WalletID != walletID {
		t.Errorf("Expected %q, got %q", walletID, walletResponse.WalletID)
	}
	if walletResponse.Balance != want {
		t.Errorf("Expected %q, got %q", want, walletResponse.Balance)
	}
}

func TestGetWalletHandlerNotFound(t *testing.T) {
	stub := stubWalletReader{
		err: ErrWalletNotFound,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/wallets/{walletId}", getWalletHandler(&stub))

	walletID := "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11"

	req := httptest.NewRequest(http.MethodGet, "/api/v1/wallets/"+walletID, nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)
	var response errorResponse
	if rec.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Unmarshall json error: %v", err)
	}
	if response.Code != "wallet_not_found" {
		t.Errorf("Expected response code is \"wallet_not_found\", got %q", response.Code)
	}
}

func TestGetWalletHandlerInvalidRequest(t *testing.T) {
	stub := stubWalletReader{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/wallets/{walletId}", getWalletHandler(&stub))
	walletID := "g0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11"

	req := httptest.NewRequest(http.MethodGet, "/api/v1/wallets/"+walletID, nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)
	var response errorResponse
	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Unmarshall json error: %v", err)
	}
	if response.Code != "invalid_request" {
		t.Errorf("Expected response code is \"invalid_request\", got %q", response.Code)
	}
	if stub.walletID != "" {
		t.Errorf("Expected stub repository is empty, got %q", stub.walletID)
	}
}

func TestGetWalletHandlerInternalError(t *testing.T) {
	stub := stubWalletReader{
		err: errors.New("database connection"),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/wallets/{walletId}", getWalletHandler(&stub))
	walletID := "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11"

	req := httptest.NewRequest(http.MethodGet, "/api/v1/wallets/"+walletID, nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)
	var response errorResponse
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("Expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Unmarshall json error: %v", err)
	}
	if response.Code != "internal_error" {
		t.Errorf("Expected response code is \"internal_error\", got %q", response.Code)
	}
}

func TestDecodeWalletRequest(t *testing.T) {
	tests := []struct {
		name           string
		inputString    string
		expectedWallet WalletRequest
		wantErr        bool
	}{
		{
			name:           "valid_json",
			inputString:    `{"walletId": "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "operationType": "DEPOSIT", "amount": 0.10}`,
			expectedWallet: WalletRequest{WalletID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", OperationType: "DEPOSIT", Amount: "0.10"},
			wantErr:        false,
		},
		{
			name:           "invalid_json",
			inputString:    `{"amount":`,
			expectedWallet: WalletRequest{},
			wantErr:        true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			reader := strings.NewReader(test.inputString)
			got, err := decodeWalletRequest(reader)

			if err != nil && !test.wantErr {
				t.Fatalf("Unexpected error: %v", err)
			}
			if err == nil && test.wantErr {
				t.Errorf("Expected err but got nil")
			}
			if got != test.expectedWallet {
				t.Errorf("Expected %v, got %v", test.expectedWallet, got)
			}
		})
	}
}
