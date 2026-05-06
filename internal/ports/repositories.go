package ports

import (
	"ledger-interview/internal/domain"
)

type AccountRepository interface {
	Create(account domain.Account) error
	GetByID(id string) (domain.Account, error)
	Update(account domain.Account) error
}

type TransactionRepository interface {
	Create(transaction domain.Transaction) error
}
