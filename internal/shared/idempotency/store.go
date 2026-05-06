package idempotency

import (
	"ledger-interview/internal/domain"
	"time"
)

type TransactionStore interface {
	Get(key string, now time.Time) (domain.Transaction, bool, error)
	Store(key string, transaction domain.Transaction, expiresAt time.Time) error
}
