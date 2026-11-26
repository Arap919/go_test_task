package wallets

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

type WalletRequest struct {
	WalletID      string        `json:"walletId"`
	OperationType OperationType `json:"operationType"`
	Amount        json.Number   `json:"amount"`
}

var ErrAmountShouldBeGreaterZero = errors.New("amount should be greater then zero")
var ErrFractionalPart = errors.New("the fractional part is more than two characters.")

type OperationType string

const (
	OperationDeposit  OperationType = "DEPOSIT"
	OperationWithdraw OperationType = "WITHDRAW"
)

func parseAmount(amount json.Number) (int64, error) {
	before, after, _ := strings.Cut(amount.String(), ".")
	if len(after) > 2 {
		return 0, ErrFractionalPart
	}
	after += strings.Repeat("0", 2-len(after))
	minorUnits := before + after
	result, err := strconv.ParseInt(minorUnits, 10, 64)
	if err != nil {
		return 0, err
	}
	if result <= 0 {
		return 0, ErrAmountShouldBeGreaterZero
	}
	return result, nil
}

func (o OperationType) IsValid() bool {
	switch o {
	case OperationDeposit, OperationWithdraw:
		return true
	}
	return false
}
