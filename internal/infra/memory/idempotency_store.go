package memory

import (
	"ledger-interview/internal/domain"
	"sync"
	"time"
)

type TransactionIdempotencyStore struct {
	mu      sync.Mutex
	records map[string]idempotencyRecord
}

type idempotencyRecord struct {
	transaction domain.Transaction
	expiresAt   time.Time
}

func NewTransactionIdempotencyStore() *TransactionIdempotencyStore {
	return &TransactionIdempotencyStore{
		records: map[string]idempotencyRecord{},
	}
}

func (s *TransactionIdempotencyStore) Get(key string, now time.Time) (domain.Transaction, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.evictExpired(now)
	record, exists := s.records[key]
	if !exists {
		return domain.Transaction{}, false, nil
	}
	return record.transaction, true, nil
}

func (s *TransactionIdempotencyStore) Store(key string, transaction domain.Transaction, expiresAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.records[key] = idempotencyRecord{
		transaction: transaction,
		expiresAt:   expiresAt,
	}
	return nil
}

func (s *TransactionIdempotencyStore) evictExpired(now time.Time) {
	for key, record := range s.records {
		if now.After(record.expiresAt) {
			delete(s.records, key)
		}
	}
}
