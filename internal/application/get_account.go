package application

import (
	"context"
	"periferia/internal/domain"
)

type GetAccountInput struct {
	ID domain.AccountID
}

type GetAccountOutput struct {
	Account domain.Account
}

type GetAccount struct {
	accounts AccountRepository
}

func NewGetAccount(accounts AccountRepository) GetAccount {
	return GetAccount{accounts: accounts}
}

func (uc GetAccount) Execute(ctx context.Context, input GetAccountInput) (GetAccountOutput, error) {
	account, err := uc.accounts.Get(ctx, input.ID)
	if err != nil {
		return GetAccountOutput{}, err
	}
	return GetAccountOutput{Account: account}, nil
}
