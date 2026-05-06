package domain

import (
	"errors"
	"testing"
)

func TestParseDirection(t *testing.T) {
	t.Parallel()

	dir, err := ParseDirection("debit")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dir != Debit {
		t.Fatalf("expected debit, got %s", dir)
	}

	_, err = ParseDirection("invalid")
	if !errors.Is(err, ErrInvalidDirection) {
		t.Fatalf("expected ErrInvalidDirection, got %v", err)
	}
}

func TestAccountApplyEntry(t *testing.T) {
	t.Parallel()

	account := Account{ID: "a1", Direction: Debit, Balance: NewMoneyFromCents(100)}
	if err := account.ApplyEntry(Entry{AccountID: "a1", Direction: Debit, Amount: NewMoneyFromCents(40)}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if account.Balance.Cents() != 140 {
		t.Fatalf("expected 140, got %d", account.Balance.Cents())
	}

	if err := account.ApplyEntry(Entry{AccountID: "a1", Direction: Credit, Amount: NewMoneyFromCents(30)}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if account.Balance.Cents() != 110 {
		t.Fatalf("expected 110, got %d", account.Balance.Cents())
	}
}

func TestEntryValidate(t *testing.T) {
	t.Parallel()

	valid := Entry{
		AccountID: "acc",
		Direction: Debit,
		Amount:    NewMoneyFromCents(100),
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("expected valid entry, got %v", err)
	}

	invalidAmount := Entry{
		AccountID: "acc",
		Direction: Debit,
		Amount:    NewMoneyFromCents(0),
	}
	if !errors.Is(invalidAmount.Validate(), ErrInvalidAmount) {
		t.Fatalf("expected ErrInvalidAmount")
	}
}

func TestTransactionValidate(t *testing.T) {
	t.Parallel()

	tx := Transaction{
		ID: "tx1",
		Entries: []Entry{
			{AccountID: "a1", Direction: Debit, Amount: NewMoneyFromCents(100)},
			{AccountID: "a2", Direction: Credit, Amount: NewMoneyFromCents(100)},
		},
	}
	if err := tx.Validate(); err != nil {
		t.Fatalf("expected valid transaction, got %v", err)
	}

	unbalanced := Transaction{
		ID: "tx2",
		Entries: []Entry{
			{AccountID: "a1", Direction: Debit, Amount: NewMoneyFromCents(100)},
			{AccountID: "a2", Direction: Credit, Amount: NewMoneyFromCents(90)},
		},
	}
	if !errors.Is(unbalanced.Validate(), ErrUnbalancedTransaction) {
		t.Fatalf("expected ErrUnbalancedTransaction")
	}

	missingEntries := Transaction{ID: "tx3", Entries: []Entry{{AccountID: "a1", Direction: Debit, Amount: NewMoneyFromCents(100)}}}
	if !errors.Is(missingEntries.Validate(), ErrMissingEntries) {
		t.Fatalf("expected ErrMissingEntries")
	}
}
