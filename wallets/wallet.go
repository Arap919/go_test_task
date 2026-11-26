package wallets

import "errors"

var ErrWalletNotFound = errors.New("wallet not found")
var ErrInsufficientFunds = errors.New("insufficient balance")

type Wallet struct {
	WalletID string
	Balance  int64
}
