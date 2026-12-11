package domain

import (
	"math"
	"strings"
)

type AccountID string

// Account keeps its state private so balance changes can only go through the
// domain operations below.
type Account struct {
	id      AccountID
	owner   string
	balance Money
}

func NewAccount(id AccountID, owner string, initialBalance Money) (Account, error) {
	if strings.TrimSpace(owner) == "" {
		return Account{}, ErrInvalidOwner
	}
	if initialBalance < 0 {
		return Account{}, ErrInvalidInitialBalance
	}
	return Account{id: id, owner: owner, balance: initialBalance}, nil
}

func (a Account) ID() AccountID { return a.id }

func (a Account) Owner() string { return a.owner }

func (a Account) Balance() Money { return a.balance }

func (a *Account) Debit(amount Money) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	if a.balance < amount {
		return ErrInsufficientFunds
	}
	a.balance -= amount
	return nil
}

func (a *Account) Credit(amount Money) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	if amount > Money(math.MaxInt64)-a.balance {
		return ErrBalanceOverflow
	}
	a.balance += amount
	return nil
}

func MoveMoney(from, to Account, amount Money) (Account, Account, error) {
	if err := ValidateMove(from.ID(), to.ID(), amount); err != nil {
		return Account{}, Account{}, err
	}
	if err := from.Debit(amount); err != nil {
		return Account{}, Account{}, err
	}
	if err := to.Credit(amount); err != nil {
		return Account{}, Account{}, err
	}
	return from, to, nil
}

func ValidateMove(fromID, toID AccountID, amount Money) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	if fromID == toID {
		return ErrSameAccount
	}
	return nil
}
