package domain

import "errors"

var (
	ErrInvalidOwner          = errors.New("owner must not be empty")
	ErrInvalidInitialBalance = errors.New("initial balance must not be negative")
	ErrInvalidAmount         = errors.New("amount must be greater than zero")
	ErrSameAccount           = errors.New("source and destination accounts must be different")
	ErrAccountNotFound       = errors.New("account not found")
	ErrInsufficientFunds     = errors.New("source account has insufficient funds")
	ErrBalanceOverflow       = errors.New("destination balance would overflow")
)
