package httpapi

import (
	"periferia/internal/application"
	"periferia/internal/domain"
)

type accountRequest struct {
	Owner          string `json:"owner"`
	InitialBalance int64  `json:"initial_balance"`
}

type transferRequest struct {
	FromAccountID string `json:"from_account_id"`
	ToAccountID   string `json:"to_account_id"`
	Amount        int64  `json:"amount"`
}

type accountResponse struct {
	ID      string `json:"id"`
	Owner   string `json:"owner"`
	Balance int64  `json:"balance"`
}

type transferResponse struct {
	ID            string `json:"id"`
	FromAccountID string `json:"from_account_id"`
	ToAccountID   string `json:"to_account_id"`
	Amount        int64  `json:"amount"`
	CreatedAt     string `json:"created_at"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func toCreateAccountInput(request accountRequest) application.CreateAccountInput {
	return application.CreateAccountInput{
		Owner:          request.Owner,
		InitialBalance: domain.Money(request.InitialBalance),
	}
}

func toTransferFundsInput(request transferRequest) application.TransferFundsInput {
	return application.TransferFundsInput{
		FromAccountID: domain.AccountID(request.FromAccountID),
		ToAccountID:   domain.AccountID(request.ToAccountID),
		Amount:        domain.Money(request.Amount),
	}
}

func toAccountResponse(account domain.Account) accountResponse {
	return accountResponse{
		ID:      string(account.ID()),
		Owner:   account.Owner(),
		Balance: int64(account.Balance()),
	}
}

func toTransferResponse(transfer domain.Transfer) transferResponse {
	return transferResponse{
		ID:            string(transfer.ID()),
		FromAccountID: string(transfer.FromAccountID()),
		ToAccountID:   string(transfer.ToAccountID()),
		Amount:        int64(transfer.Amount()),
		CreatedAt: transfer.CreatedAt().UTC().Format(
			"2006-01-02T15:04:05Z",
		),
	}
}
