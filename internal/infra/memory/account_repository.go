package memory

import (
	"ledger-interview/internal/application"
	"ledger-interview/internal/domain"
	"sync"
)

type AccountRepository struct {
	mu       sync.RWMutex
	accounts map[string]domain.Account
}

func NewAccountRepository() *AccountRepository {
	return &AccountRepository{accounts: map[string]domain.Account{}}
}

func (r *AccountRepository) Create(account domain.Account) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.accounts[account.ID]; exists {
		return application.ErrAlreadyExist
	}
	r.accounts[account.ID] = account
	return nil
}

func (r *AccountRepository) GetByID(id string) (domain.Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	account, exists := r.accounts[id]
	if !exists {
		return domain.Account{}, application.ErrNotFound
	}
	return account, nil
}

func (r *AccountRepository) Update(account domain.Account) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.accounts[account.ID]; !exists {
		return application.ErrNotFound
	}
	r.accounts[account.ID] = account
	return nil
}
