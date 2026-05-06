package domain

import "fmt"

type Entry struct {
	ID        string    `json:"id"`
	AccountID string    `json:"account_id"`
	Direction Direction `json:"direction"`
	Amount    Money     `json:"amount"`
}

func (e Entry) Validate() error {
	if e.AccountID == "" {
		return fmt.Errorf("entry account_id is required")
	}
	if !e.Direction.IsValid() {
		return fmt.Errorf("%w: %s", ErrInvalidDirection, e.Direction)
	}
	if !e.Amount.IsPositive() {
		return ErrInvalidAmount
	}
	return nil
}
