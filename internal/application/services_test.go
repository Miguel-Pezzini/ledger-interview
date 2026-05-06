package application

import (
	"errors"
	"ledger-interview/internal/domain"
	"ledger-interview/internal/shared/idempotency"
	"time"
	"testing"
)

type stubID struct {
	next []string
}

func (s *stubID) NewID() string {
	if len(s.next) == 0 {
		return "generated-id"
	}
	value := s.next[0]
	s.next = s.next[1:]
	return value
}

type fakeAccountRepo struct {
	accounts map[string]domain.Account
}

func newFakeAccountRepo() *fakeAccountRepo {
	return &fakeAccountRepo{accounts: map[string]domain.Account{}}
}

func (r *fakeAccountRepo) Create(account domain.Account) error {
	if _, exists := r.accounts[account.ID]; exists {
		return ErrAlreadyExist
	}
	r.accounts[account.ID] = account
	return nil
}

func (r *fakeAccountRepo) GetByID(id string) (domain.Account, error) {
	account, exists := r.accounts[id]
	if !exists {
		return domain.Account{}, ErrNotFound
	}
	return account, nil
}

func (r *fakeAccountRepo) Update(account domain.Account) error {
	if _, exists := r.accounts[account.ID]; !exists {
		return ErrNotFound
	}
	r.accounts[account.ID] = account
	return nil
}

type fakeTransactionRepo struct {
	transactions map[string]domain.Transaction
}

func newFakeTransactionRepo() *fakeTransactionRepo {
	return &fakeTransactionRepo{
		transactions: map[string]domain.Transaction{},
	}
}

func (r *fakeTransactionRepo) Create(transaction domain.Transaction) error {
	if _, exists := r.transactions[transaction.ID]; exists {
		return ErrAlreadyExist
	}
	r.transactions[transaction.ID] = transaction
	return nil
}

type fakeIdempotencyStore struct {
	records map[string]domain.Transaction
}

func newFakeIdempotencyStore() *fakeIdempotencyStore {
	return &fakeIdempotencyStore{records: map[string]domain.Transaction{}}
}

var _ idempotency.TransactionStore = (*fakeIdempotencyStore)(nil)

func (s *fakeIdempotencyStore) Get(key string, _ time.Time) (domain.Transaction, bool, error) {
	tx, ok := s.records[key]
	return tx, ok, nil
}

func (s *fakeIdempotencyStore) Store(key string, transaction domain.Transaction, _ time.Time) error {
	s.records[key] = transaction
	return nil
}

func TestCreateAccount(t *testing.T) {
	t.Parallel()
	repo := newFakeAccountRepo()
	ids := &stubID{next: []string{"acc-1"}}
	service := NewAccountService(repo, ids)

	account, err := service.Create(CreateAccountInput{
		Name:      "cash",
		Direction: "debit",
		Balance:   domain.NewMoneyFromCents(0),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if account.ID != "acc-1" {
		t.Fatalf("expected generated id, got %s", account.ID)
	}
	if account.Direction != domain.Debit {
		t.Fatalf("expected debit direction")
	}
}

func TestCreateTransactionUpdatesBalances(t *testing.T) {
	t.Parallel()
	accountRepo := newFakeAccountRepo()
	transactionRepo := newFakeTransactionRepo()
	idempotencyStore := newFakeIdempotencyStore()
	ids := &stubID{next: []string{"tx-1", "e-1", "e-2"}}

	accountRepo.accounts["a1"] = domain.Account{ID: "a1", Direction: domain.Debit, Balance: domain.NewMoneyFromCents(0)}
	accountRepo.accounts["a2"] = domain.Account{ID: "a2", Direction: domain.Credit, Balance: domain.NewMoneyFromCents(0)}

	service := NewTransactionService(accountRepo, transactionRepo, idempotencyStore, ids)
	_, err := service.Create(CreateTransactionInput{
		Name: "move",
		Entries: []CreateEntryInput{
			{AccountID: "a1", Direction: "debit", Amount: domain.NewMoneyFromCents(100)},
			{AccountID: "a2", Direction: "credit", Amount: domain.NewMoneyFromCents(100)},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := accountRepo.accounts["a1"].Balance.Cents(); got != 100 {
		t.Fatalf("expected a1 balance 100, got %d", got)
	}
	if got := accountRepo.accounts["a2"].Balance.Cents(); got != 100 {
		t.Fatalf("expected a2 balance 100, got %d", got)
	}
}

func TestCreateTransactionRejectsUnbalanced(t *testing.T) {
	t.Parallel()
	accountRepo := newFakeAccountRepo()
	transactionRepo := newFakeTransactionRepo()
	idempotencyStore := newFakeIdempotencyStore()
	ids := &stubID{}
	service := NewTransactionService(accountRepo, transactionRepo, idempotencyStore, ids)

	_, err := service.Create(CreateTransactionInput{
		Entries: []CreateEntryInput{
			{AccountID: "a1", Direction: "debit", Amount: domain.NewMoneyFromCents(100)},
			{AccountID: "a2", Direction: "credit", Amount: domain.NewMoneyFromCents(10)},
		},
	})
	if !errors.Is(err, domain.ErrUnbalancedTransaction) {
		t.Fatalf("expected ErrUnbalancedTransaction, got %v", err)
	}
}

func TestCreateTransactionIsIdempotentWithinTTL(t *testing.T) {
	t.Parallel()
	accountRepo := newFakeAccountRepo()
	transactionRepo := newFakeTransactionRepo()
	idempotencyStore := newFakeIdempotencyStore()
	ids := &stubID{next: []string{"tx-1", "e-1", "e-2", "tx-2", "e-3", "e-4"}}

	accountRepo.accounts["a1"] = domain.Account{ID: "a1", Direction: domain.Debit, Balance: domain.NewMoneyFromCents(0)}
	accountRepo.accounts["a2"] = domain.Account{ID: "a2", Direction: domain.Credit, Balance: domain.NewMoneyFromCents(0)}

	service := NewTransactionService(accountRepo, transactionRepo, idempotencyStore, ids)
	input := CreateTransactionInput{
		Name:           "move",
		IdempotencyKey: "idem-key-1",
		Entries: []CreateEntryInput{
			{AccountID: "a1", Direction: "debit", Amount: domain.NewMoneyFromCents(100)},
			{AccountID: "a2", Direction: "credit", Amount: domain.NewMoneyFromCents(100)},
		},
	}

	first, err := service.Create(input)
	if err != nil {
		t.Fatalf("unexpected first error: %v", err)
	}
	second, err := service.Create(input)
	if err != nil {
		t.Fatalf("unexpected second error: %v", err)
	}

	if first.ID != second.ID {
		t.Fatalf("expected same transaction id for idempotent request")
	}
	if got := accountRepo.accounts["a1"].Balance.Cents(); got != 100 {
		t.Fatalf("expected a1 balance 100 after duplicate request, got %d", got)
	}
}

func TestGetAccountNotFound(t *testing.T) {
	t.Parallel()
	service := NewAccountService(newFakeAccountRepo(), &stubID{})
	_, err := service.Get("missing")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
