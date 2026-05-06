package domain

import "errors"

var (
	ErrInvalidDirection      = errors.New("invalid direction")
	ErrInvalidAmount         = errors.New("invalid amount")
	ErrUnbalancedTransaction = errors.New("transaction entries are not balanced")
	ErrMissingEntries        = errors.New("transaction requires at least two entries")
)
