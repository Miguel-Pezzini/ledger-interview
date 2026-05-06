package domain

import "fmt"

type Account struct {
	ID        string    `json:"id"`
	Name      string    `json:"name,omitempty"`
	Balance   Money     `json:"balance"`
	Direction Direction `json:"direction"`
}

func NewAccount(id, name string, balance Money, direction Direction) (*Account, error) {
	if id == "" {
		return nil, fmt.Errorf("account id is required")
	}
	if !direction.IsValid() {
		return nil, fmt.Errorf("%w: %s", ErrInvalidDirection, direction)
	}
	return &Account{
		ID:        id,
		Name:      name,
		Balance:   balance,
		Direction: direction,
	}, nil
}

func (a *Account) ApplyEntry(entry Entry) error {
	if !entry.Amount.IsPositive() {
		return ErrInvalidAmount
	}
	if !entry.Direction.IsValid() {
		return fmt.Errorf("%w: %s", ErrInvalidDirection, entry.Direction)
	}
	if a.Direction == entry.Direction {
		a.Balance = a.Balance.Add(entry.Amount)
		return nil
	}
	a.Balance = a.Balance.Sub(entry.Amount)
	return nil
}
