package memory

import (
	"ledger-interview/internal/application"
	"ledger-interview/internal/domain"
	"sync"
)

type TransactionRepository struct {
	mu           sync.Mutex
	transactions map[string]domain.Transaction
}

func NewTransactionRepository() *TransactionRepository {
	return &TransactionRepository{
		transactions: map[string]domain.Transaction{},
	}
}

func (r *TransactionRepository) Create(tx domain.Transaction) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.transactions[tx.ID]; exists {
		return application.ErrAlreadyExist
	}
	r.transactions[tx.ID] = tx
	return nil
}
