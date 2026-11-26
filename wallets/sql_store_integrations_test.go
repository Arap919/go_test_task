package wallets

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestConcurrentWithdrawal(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	database, err := sql.Open("pgx", databaseURL)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer database.Close()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	if err := database.PingContext(ctx); err != nil {
		database.Close()
		t.Fatalf("ping database: %v", err)
	}

	var wallet Wallet

	err = database.QueryRowContext(
		ctx,
		`INSERT INTO wallets (balance)
		VALUES ($1)
		RETURNING wallet_id`,
		1000,
	).Scan(&wallet.WalletID)

	if err != nil {
		t.Fatalf("insert wallet: %v", err)
	}

	sqlStore := NewSQLStore(database)

	got, err := sqlStore.GetBalance(ctx, wallet.WalletID)

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if got.Balance != int64(1000) {
		t.Fatalf("Expected balance 1000, got %d", got.Balance)
	}

	start := make(chan struct{})
	results := make(chan error, 2)

	for i := 0; i < 2; i++ {
		go func() {
			<-start
			_, err := sqlStore.Withdrawal(ctx, wallet.WalletID, 800)
			results <- err
		}()
	}

	close(start)

	var successWithdrawalCount int
	var lossWithdrawalCount int
	for range 2 {
		err := <-results
		switch {
		case err == nil:
			successWithdrawalCount++
		case errors.Is(err, ErrInsufficientFunds):
			lossWithdrawalCount++
		default:
			t.Errorf("Unexpected concurrent withdrawal error: %v", err)
		}
	}

	if successWithdrawalCount != 1 || lossWithdrawalCount != 1 {
		t.Errorf("Expected 1 succes withdrawal and 1 failed withdrawal but doesn't meet")
	}

	got, err = sqlStore.GetBalance(ctx, wallet.WalletID)

	if err != nil {
		t.Errorf("Unexpected get balance error: %v", err)
	}
	if got.Balance != int64(200) {
		t.Errorf("Expected balance is 200, got %d", got.Balance)
	}
}
