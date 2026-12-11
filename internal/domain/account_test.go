package domain

import (
	"errors"
	"math"
	"testing"
)

func TestMoveMoneyRejectsOverflowWithoutChangingAccounts(t *testing.T) {
	from, err := NewAccount("acc_1", "Ana", 10)
	if err != nil {
		t.Fatal(err)
	}
	to, err := NewAccount("acc_2", "Luis", Money(math.MaxInt64))
	if err != nil {
		t.Fatal(err)
	}

	_, _, err = MoveMoney(from, to, 1)
	if !errors.Is(err, ErrBalanceOverflow) {
		t.Fatalf("error = %v, want ErrBalanceOverflow", err)
	}
	if from.Balance() != 10 || to.Balance() != Money(math.MaxInt64) {
		t.Fatalf("input accounts changed after failed transfer: from=%d to=%d", from.Balance(), to.Balance())
	}
}

func TestAccountValidations(t *testing.T) {
	if _, err := NewAccount("", "", 0); !errors.Is(err, ErrInvalidOwner) {
		t.Fatalf("error = %v, want ErrInvalidOwner", err)
	}
	if _, err := NewAccount("", "Ana", -1); !errors.Is(err, ErrInvalidInitialBalance) {
		t.Fatalf("error = %v, want ErrInvalidInitialBalance", err)
	}

	account, err := NewAccount("acc_1", "Ana", 10)
	if err != nil {
		t.Fatal(err)
	}
	if err := account.Debit(11); !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("error = %v, want ErrInsufficientFunds", err)
	}
	if account.Balance() != 10 {
		t.Fatalf("balance = %d, want 10", account.Balance())
	}
}

func TestDebitAndCredit(t *testing.T) {
	account, err := NewAccount("acc_1", "Ana", 100)
	if err != nil {
		t.Fatal(err)
	}
	if err := account.Debit(40); err != nil {
		t.Fatal(err)
	}
	if err := account.Credit(25); err != nil {
		t.Fatal(err)
	}
	if account.Balance() != 85 {
		t.Fatalf("balance = %d, want 85", account.Balance())
	}

	for _, amount := range []Money{0, -1} {
		if err := account.Debit(amount); !errors.Is(err, ErrInvalidAmount) {
			t.Fatalf("debit(%d) error = %v, want ErrInvalidAmount", amount, err)
		}
		if err := account.Credit(amount); !errors.Is(err, ErrInvalidAmount) {
			t.Fatalf("credit(%d) error = %v, want ErrInvalidAmount", amount, err)
		}
	}
}

func TestTransferValidations(t *testing.T) {
	if _, err := NewAccount("acc_1", "   ", 0); !errors.Is(err, ErrInvalidOwner) {
		t.Fatalf("error = %v, want ErrInvalidOwner", err)
	}

	for _, amount := range []Money{0, -1} {
		err := ValidateMove("acc_1", "acc_2", amount)
		if !errors.Is(err, ErrInvalidAmount) {
			t.Fatalf("ValidateMove(%d) error = %v, want ErrInvalidAmount", amount, err)
		}
	}
	if err := ValidateMove("acc_1", "acc_1", 1); !errors.Is(err, ErrSameAccount) {
		t.Fatalf("error = %v, want ErrSameAccount", err)
	}
}
