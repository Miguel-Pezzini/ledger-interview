package domain

import "fmt"

type Direction string

const (
	Debit  Direction = "debit"
	Credit Direction = "credit"
)

func ParseDirection(value string) (Direction, error) {
	direction := Direction(value)
	if !direction.IsValid() {
		return "", fmt.Errorf("%w: %s", ErrInvalidDirection, value)
	}
	return direction, nil
}

func (d Direction) IsValid() bool {
	return d == Debit || d == Credit
}
