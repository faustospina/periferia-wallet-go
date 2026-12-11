package domain

import "time"

type TransferID string

type Transfer struct {
	id            TransferID
	fromAccountID AccountID
	toAccountID   AccountID
	amount        Money
	createdAt     time.Time
}

func NewTransfer(id TransferID, fromAccountID, toAccountID AccountID, amount Money, createdAt time.Time) Transfer {
	return Transfer{id: id, fromAccountID: fromAccountID, toAccountID: toAccountID, amount: amount, createdAt: createdAt}
}

func (t Transfer) ID() TransferID { return t.id }

func (t Transfer) FromAccountID() AccountID { return t.fromAccountID }

func (t Transfer) ToAccountID() AccountID { return t.toAccountID }

func (t Transfer) Amount() Money { return t.amount }

func (t Transfer) CreatedAt() time.Time { return t.createdAt }
