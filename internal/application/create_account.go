package application

import (
	"context"
	"periferia/internal/domain"
)

type CreateAccountInput struct {
	Owner          string
	InitialBalance domain.Money
}

type CreateAccountOutput struct {
	Account domain.Account
}

type CreateAccount struct {
	accounts AccountRepository
}

func NewCreateAccount(accounts AccountRepository) CreateAccount {
	return CreateAccount{accounts: accounts}
}

func (uc CreateAccount) Execute(ctx context.Context, input CreateAccountInput) (CreateAccountOutput, error) {
	account, err := domain.NewAccount("", input.Owner, input.InitialBalance)
	if err != nil {
		return CreateAccountOutput{}, err
	}
	created, err := uc.accounts.Create(ctx, account)
	if err != nil {
		return CreateAccountOutput{}, err
	}
	return CreateAccountOutput{Account: created}, nil
}
