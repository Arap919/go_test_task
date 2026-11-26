package wallets

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

const getWalletQuery = `SELECT wallet_id, balance
    FROM wallets
    WHERE wallet_id=$1`

func TestGetWallet(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create mock: %v", err)
	}
	defer db.Close()

	const walletID = "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11"
	const balance int64 = 100000
	columns := []string{"wallet_id", "balance"}
	sqlStore := NewSQLStore(db)

	mock.ExpectQuery(regexp.QuoteMeta(getWalletQuery)).
		WithArgs(walletID).
		WillReturnRows(sqlmock.NewRows(columns).AddRow(walletID, balance))

	got, err := sqlStore.GetBalance(context.Background(), walletID)
	if errors.Is(err, ErrWalletNotFound) {
		t.Errorf("expected a wallet, got error %v", err)
	}
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedWallet := Wallet{WalletID: walletID, Balance: balance}
	if got != expectedWallet {
		t.Errorf("got wallet %v, want %v", got, expectedWallet)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet mock expectations: %v", err)
	}
}

func TestGetWalletNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create mock: %v", err)
	}
	defer db.Close()

	const walletID = "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a33"
	sqlStore := NewSQLStore(db)

	mock.ExpectQuery(regexp.QuoteMeta(getWalletQuery)).
		WillReturnError(sql.ErrNoRows)

	got, err := sqlStore.GetBalance(context.Background(), walletID)
	if !errors.Is(err, ErrWalletNotFound) {
		t.Errorf("got error %v, want %v", err, ErrWalletNotFound)
	}
	if got != (Wallet{}) {
		t.Errorf("got wallet %v, want an empty wallet", got)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet mock expectations: %v", err)
	}
}

func TestGetWalletContextCancelled(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create mock: %v", err)
	}
	defer db.Close()

	const walletID = "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a33"
	sqlStore := NewSQLStore(db)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	got, err := sqlStore.GetBalance(ctx, walletID)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got error %v, want %v", err, context.Canceled)
	}
	if got != (Wallet{}) {
		t.Errorf("got wallet %v, want an empty wallet", got)
	}
}

func TestGetWalletDBError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create mock: %v", err)
	}
	defer db.Close()

	const walletID = "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12"
	sqlStore := NewSQLStore(db)
	dbErr := errors.New("db error")

	mock.ExpectQuery(regexp.QuoteMeta(getWalletQuery)).
		WillReturnError(dbErr)

	got, err := sqlStore.GetBalance(context.Background(), walletID)
	if !errors.Is(err, dbErr) {
		t.Errorf("got error %v, want %v", err, dbErr)
	}
	if got != (Wallet{}) {
		t.Errorf("got wallet %v, want an empty wallet", got)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet mock expectations: %v", err)
	}
}

const depositQuery = `UPDATE wallets
    SET balance = balance + $2
    WHERE wallet_id = $1
    RETURNING wallet_id, balance`

func TestDeposit(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create mock: %v", err)
	}
	defer db.Close()

	const walletID = "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12"
	const amount int64 = 10
	const balance int64 = 25060
	columns := []string{"wallet_id", "balance"}
	sqlStore := NewSQLStore(db)

	mock.ExpectQuery(regexp.QuoteMeta(depositQuery)).
		WithArgs(walletID, amount).
		WillReturnRows(sqlmock.NewRows(columns).AddRow(walletID, balance))

	got, err := sqlStore.Deposit(context.Background(), walletID, amount)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedWallet := Wallet{WalletID: walletID, Balance: balance}
	if got != expectedWallet {
		t.Errorf("got wallet %v, want %v", got, expectedWallet)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet mock expectations: %v", err)
	}
}

func TestDepositWalletNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create mock: %v", err)
	}
	defer db.Close()

	const walletID = "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a33"
	const amount int64 = 10
	sqlStore := NewSQLStore(db)

	mock.ExpectQuery(regexp.QuoteMeta(depositQuery)).
		WillReturnError(sql.ErrNoRows)

	got, err := sqlStore.Deposit(context.Background(), walletID, amount)
	if !errors.Is(err, ErrWalletNotFound) {
		t.Errorf("got error %v, want %v", err, ErrWalletNotFound)
	}
	if got != (Wallet{}) {
		t.Errorf("got wallet %v, want an empty wallet", got)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet mock expectations: %v", err)
	}
}

func TestDepositContextCancelled(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create mock: %v", err)
	}
	defer db.Close()

	const walletID = "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12"
	const amount int64 = 10
	sqlStore := NewSQLStore(db)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	got, err := sqlStore.Deposit(ctx, walletID, amount)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got error %v, want %v", err, context.Canceled)
	}
	if got != (Wallet{}) {
		t.Errorf("got wallet %v, want an empty wallet", got)
	}
}

func TestDepositDBError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create mock: %v", err)
	}
	defer db.Close()

	const walletID = "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12"
	const amount int64 = 10
	sqlStore := NewSQLStore(db)
	dbErr := errors.New("db error")

	mock.ExpectQuery(regexp.QuoteMeta(depositQuery)).
		WillReturnError(dbErr)

	got, err := sqlStore.Deposit(context.Background(), walletID, amount)
	if !errors.Is(err, dbErr) {
		t.Errorf("got error %v, want %v", err, dbErr)
	}
	if got != (Wallet{}) {
		t.Errorf("got wallet %v, want an empty wallet", got)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet mock expectations: %v", err)
	}
}

const withdrawalQuery = `UPDATE wallets
    SET balance = balance - $2
    WHERE wallet_id = $1 AND balance >= $2
    RETURNING wallet_id, balance`

func TestWithdrawal(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create mock: %v", err)
	}
	defer db.Close()

	const walletID = "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12"
	const amount int64 = 10
	const balance int64 = 25040
	columns := []string{"wallet_id", "balance"}
	sqlStore := NewSQLStore(db)

	mock.ExpectQuery(regexp.QuoteMeta(withdrawalQuery)).
		WithArgs(walletID, 10).
		WillReturnRows(sqlmock.NewRows(columns).AddRow(walletID, balance))

	got, err := sqlStore.Withdrawal(context.Background(), walletID, amount)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedWallet := Wallet{WalletID: walletID, Balance: balance}
	if got != expectedWallet {
		t.Errorf("got wallet %v, want %v", got, expectedWallet)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet mock expectations: %v", err)
	}
}

func TestWithdrawalInsufficientFunds(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create mock: %v", err)
	}
	defer db.Close()

	const walletID = "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12"
	const amount int64 = 25051
	columns := []string{"wallet_id", "balance"}
	sqlStore := NewSQLStore(db)

	mock.ExpectQuery(regexp.QuoteMeta(withdrawalQuery)).
		WithArgs(walletID, amount).
		WillReturnRows(sqlmock.NewRows(columns))

	mock.ExpectQuery(regexp.QuoteMeta(getWalletQuery)).
		WithArgs(walletID).
		WillReturnRows(sqlmock.NewRows(columns).AddRow(walletID, int64(25050)))

	got, err := sqlStore.Withdrawal(context.Background(), walletID, amount)
	if !errors.Is(err, ErrInsufficientFunds) {
		t.Errorf("got error %v, want %v", err, ErrInsufficientFunds)
	}
	if got != (Wallet{}) {
		t.Errorf("got wallet %v, want an empty wallet", got)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet mock expectations: %v", err)
	}
}

func TestWithdrawalWalletNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create mock: %v", err)
	}
	defer db.Close()

	const walletID = "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a33"
	const amount int64 = 25051
	columns := []string{"wallet_id", "balance"}
	sqlStore := NewSQLStore(db)

	mock.ExpectQuery(regexp.QuoteMeta(withdrawalQuery)).
		WithArgs(walletID, amount).
		WillReturnRows(sqlmock.NewRows(columns))

	mock.ExpectQuery(regexp.QuoteMeta(getWalletQuery)).
		WithArgs(walletID).
		WillReturnRows(sqlmock.NewRows(columns))

	got, err := sqlStore.Withdrawal(context.Background(), walletID, amount)
	if !errors.Is(err, ErrWalletNotFound) {
		t.Errorf("got error %v, want %v", err, ErrWalletNotFound)
	}
	if got != (Wallet{}) {
		t.Errorf("got wallet %v, want an empty wallet", got)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet mock expectations: %v", err)
	}
}

func TestWithdrawalLookupError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create mock: %v", err)
	}
	defer db.Close()

	const walletID = "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12"
	const amount int64 = 25051
	lookupErr := errors.New("wallet lookup failed")
	columns := []string{"wallet_id", "balance"}
	sqlStore := NewSQLStore(db)

	mock.ExpectQuery(regexp.QuoteMeta(withdrawalQuery)).
		WithArgs(walletID, amount).
		WillReturnRows(sqlmock.NewRows(columns))

	mock.ExpectQuery(regexp.QuoteMeta(getWalletQuery)).
		WithArgs(walletID).
		WillReturnError(lookupErr)

	got, err := sqlStore.Withdrawal(context.Background(), walletID, amount)
	if !errors.Is(err, lookupErr) {
		t.Errorf("got error %v, want %v", err, lookupErr)
	}
	if got != (Wallet{}) {
		t.Errorf("got wallet %v, want an empty wallet", got)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet mock expectations: %v", err)
	}
}

func TestWithdrawalUpdateError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create mock: %v", err)
	}
	defer db.Close()

	const walletID = "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12"
	const amount int64 = 25051
	updateErr := errors.New("withdrawal update failed")
	sqlStore := NewSQLStore(db)

	mock.ExpectQuery(regexp.QuoteMeta(withdrawalQuery)).
		WithArgs(walletID, amount).
		WillReturnError(updateErr)

	got, err := sqlStore.Withdrawal(context.Background(), walletID, amount)
	if !errors.Is(err, updateErr) {
		t.Errorf("got error %v, want %v", err, updateErr)
	}
	if got != (Wallet{}) {
		t.Errorf("got wallet %v, want an empty wallet", got)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet mock expectations: %v", err)
	}
}

func TestWithdrawalContextCancelled(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create mock: %v", err)
	}
	defer db.Close()

	sqlStore := NewSQLStore(db)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	got, err := sqlStore.Withdrawal(ctx, "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12", 10)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got error %v, want %v", err, context.Canceled)
	}
	if got != (Wallet{}) {
		t.Errorf("got wallet %v, want an empty wallet", got)
	}
}
