package application

import (
	"ledger-interview/internal/domain"
	"ledger-interview/internal/ports"
	"ledger-interview/internal/shared/idempotency"
	"time"
)

type TransactionService struct {
	accounts     ports.AccountRepository
	transactions ports.TransactionRepository
	idempotency  idempotency.TransactionStore
	ids          IDGenerator
}

func NewTransactionService(accounts ports.AccountRepository, transactions ports.TransactionRepository, idempotencyStore idempotency.TransactionStore, ids IDGenerator) *TransactionService {
	return &TransactionService{accounts: accounts, transactions: transactions, idempotency: idempotencyStore, ids: ids}
}

type CreateEntryInput struct {
	ID        string
	AccountID string
	Direction string
	Amount    domain.Money
}

type CreateTransactionInput struct {
	ID             string
	Name           string
	IdempotencyKey string
	Entries        []CreateEntryInput
}

const transactionIdempotencyTTL = 15 * time.Minute

func (s *TransactionService) Create(input CreateTransactionInput) (domain.Transaction, error) {
	now := time.Now()
	if input.IdempotencyKey != "" {
		existing, found, err := s.idempotency.Get(input.IdempotencyKey, now)
		if err != nil {
			return domain.Transaction{}, err
		}
		if found {
			return existing, nil
		}
	}

	entries := make([]domain.Entry, 0, len(input.Entries))
	for _, in := range input.Entries {
		direction, err := domain.ParseDirection(in.Direction)
		if err != nil {
			return domain.Transaction{}, err
		}
		id := in.ID
		if id == "" {
			id = s.ids.NewID()
		}
		entries = append(entries, domain.Entry{
			ID:        id,
			AccountID: in.AccountID,
			Direction: direction,
			Amount:    in.Amount,
		})
	}

	transactionID := input.ID
	if transactionID == "" {
		transactionID = s.ids.NewID()
	}

	tx := domain.Transaction{
		ID:      transactionID,
		Name:    input.Name,
		Entries: entries,
	}
	if err := tx.Validate(); err != nil {
		return domain.Transaction{}, err
	}

	for _, entry := range tx.Entries {
		account, err := s.accounts.GetByID(entry.AccountID)
		if err != nil {
			return domain.Transaction{}, err
		}
		if err := account.ApplyEntry(entry); err != nil {
			return domain.Transaction{}, err
		}
		if err := s.accounts.Update(account); err != nil {
			return domain.Transaction{}, err
		}
	}

	if err := s.transactions.Create(tx); err != nil {
		return domain.Transaction{}, err
	}
	if input.IdempotencyKey != "" {
		if err := s.idempotency.Store(input.IdempotencyKey, tx, now.Add(transactionIdempotencyTTL)); err != nil {
			return domain.Transaction{}, err
		}
	}

	return tx, nil
}
