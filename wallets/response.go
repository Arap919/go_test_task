package wallets

type WalletResponse struct {
	WalletID string `json:"walletId"`
	Balance  string `json:"balance"`
}

type errorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
