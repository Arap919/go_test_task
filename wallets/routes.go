package wallets

import "net/http"

func RegisterRoutes(mux *http.ServeMux, store *SQLStore) {
	mux.HandleFunc("GET /api/v1/wallets/{walletId}", getWalletHandler(store))
	mux.HandleFunc("POST /api/v1/wallet", postWalletHandler(store))
}
