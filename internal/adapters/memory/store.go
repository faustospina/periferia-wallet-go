package memory

import (
	"context"
	"periferia/internal/application"
	"periferia/internal/domain"
	"strconv"
	"sync"
)

type Store struct {
	mu             sync.RWMutex
	accounts       map[domain.AccountID]domain.Account
	nextAccountID  int64
	nextTransferID int64
}

func NewStore() *Store {
	return &Store{accounts: make(map[domain.AccountID]domain.Account)}
}

func (s *Store) Create(_ context.Context, account domain.Account) (domain.Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextAccountID++

	created, err := domain.NewAccount(domain.AccountID("acc_"+formatID(s.nextAccountID)),
		account.Owner(),
		account.Balance())

	if err != nil {
		return domain.Account{}, err
	}
	s.accounts[created.ID()] = created
	return created, nil
}

func (s *Store) Get(_ context.Context, id domain.AccountID) (domain.Account, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	account, ok := s.accounts[id]
	if !ok {
		return domain.Account{}, domain.ErrAccountNotFound
	}
	return account, nil
}

func (s *Store) TransferAtomically(_ context.Context, transfer application.AtomicTransfer) (domain.TransferID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	from, ok := s.accounts[transfer.FromAccountID]
	if !ok {
		return "", domain.ErrAccountNotFound
	}
	to, ok := s.accounts[transfer.ToAccountID]
	if !ok {
		return "", domain.ErrAccountNotFound
	}
	updatedFrom, updatedTo, err := transfer.Apply(from, to, transfer.Amount)
	if err != nil {
		return "", err
	}
	s.accounts[updatedFrom.ID()] = updatedFrom
	s.accounts[updatedTo.ID()] = updatedTo
	s.nextTransferID++
	return domain.TransferID("trf_" + formatID(s.nextTransferID)), nil
}

func formatID(id int64) string {
	return strconv.FormatInt(id, 10)
}
