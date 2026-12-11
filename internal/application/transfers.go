package application

import (
	"context"
	"time"

	"periferia/internal/domain"
)

type TransferFundsInput struct {
	FromAccountID domain.AccountID
	ToAccountID   domain.AccountID
	Amount        domain.Money
}

type TransferFundsOutput struct {
	Transfer domain.Transfer
}

type TransferFunds struct {
	transfers TransferRepository
}

func NewTransferFunds(transfers TransferRepository) TransferFunds {
	return TransferFunds{transfers: transfers}
}

func (uc TransferFunds) Execute(ctx context.Context, input TransferFundsInput) (TransferFundsOutput, error) {
	if err := domain.ValidateMove(input.FromAccountID, input.ToAccountID, input.Amount); err != nil {
		return TransferFundsOutput{}, err
	}
	id, err := uc.transfers.TransferAtomically(ctx, AtomicTransfer{
		FromAccountID: input.FromAccountID,
		ToAccountID:   input.ToAccountID,
		Amount:        input.Amount,
		Apply:         domain.MoveMoney,
	})
	if err != nil {
		return TransferFundsOutput{}, err
	}
	return TransferFundsOutput{Transfer: domain.NewTransfer(
		id,
		input.FromAccountID,
		input.ToAccountID,
		input.Amount,
		time.Now().UTC(),
	)}, nil
}
