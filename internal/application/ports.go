package application

import (
	"context"
	"periferia/internal/domain"
)

type AccountRepository interface {
	Create(ctx context.Context, account domain.Account) (domain.Account, error)
	Get(ctx context.Context, id domain.AccountID) (domain.Account, error)
}

type TransferOperation func(from domain.Account, to domain.Account, amount domain.Money) (updatedFrom domain.Account, updatedTo domain.Account, err error)

type AtomicTransfer struct {
	FromAccountID domain.AccountID
	ToAccountID   domain.AccountID
	Amount        domain.Money
	Apply         TransferOperation
}

type TransferRepository interface {
	TransferAtomically(ctx context.Context, transfer AtomicTransfer) (domain.TransferID, error)
}
