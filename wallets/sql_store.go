package wallets

import (
	"context"
	"database/sql"
	"errors"
)

type SQLStore struct {
	db *sql.DB
}

func NewSQLStore(db *sql.DB) *SQLStore {
	return &SQLStore{db: db}
}

func (s *SQLStore) GetBalance(ctx context.Context, uuid string) (Wallet, error) {
	if err := ctx.Err(); err != nil {
		return Wallet{}, err
	}
	var wallet Wallet

	err := s.db.QueryRowContext(
		ctx,
		`SELECT wallet_id, balance
		FROM wallets
		WHERE wallet_id=$1`,
		uuid,
	).Scan(&wallet.WalletID, &wallet.Balance)

	if errors.Is(err, sql.ErrNoRows) {
		return Wallet{}, ErrWalletNotFound
	}
	if err != nil {
		return Wallet{}, err
	}

	return wallet, nil
}

func (s *SQLStore) Deposit(ctx context.Context, uuid string, amount int64) (Wallet, error) {
	if err := ctx.Err(); err != nil {
		return Wallet{}, err
	}
	var wallet Wallet

	err := s.db.QueryRowContext(
		ctx,
		`UPDATE wallets
		SET balance = balance + $2
		WHERE wallet_id = $1
		RETURNING wallet_id, balance`,
		uuid,
		amount,
	).Scan(&wallet.WalletID, &wallet.Balance)

	if errors.Is(err, sql.ErrNoRows) {
		return Wallet{}, ErrWalletNotFound
	}
	if err != nil {
		return Wallet{}, err
	}

	return wallet, nil
}

func (s *SQLStore) Withdrawal(ctx context.Context, uuid string, amount int64) (Wallet, error) {
	if err := ctx.Err(); err != nil {
		return Wallet{}, err
	}
	var wallet Wallet

	err := s.db.QueryRowContext(
		ctx,
		`UPDATE wallets
		SET balance = balance - $2
		WHERE wallet_id = $1 AND balance >= $2
		RETURNING wallet_id, balance`,
		uuid,
		amount,
	).Scan(&wallet.WalletID, &wallet.Balance)

	if errors.Is(err, sql.ErrNoRows) {
		_, err := s.GetBalance(ctx, uuid)
		if err != nil {
			return Wallet{}, err
		}
		return Wallet{}, ErrInsufficientFunds
	}
	if err != nil {
		return Wallet{}, err
	}

	return wallet, nil
}
