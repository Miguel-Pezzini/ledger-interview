package domain

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Money represents an amount in integer cents.
type Money struct {
	cents    int64
	currency string
}

const DefaultCurrency = "USD"

func NewMoneyFromCents(cents int64) Money {
	return Money{
		cents:    cents,
		currency: DefaultCurrency,
	}
}

func NewMoneyFromCentsWithCurrency(cents int64, currency string) Money {
	normalized := normalizeCurrency(currency)
	if normalized == "" {
		normalized = DefaultCurrency
	}
	return Money{
		cents:    cents,
		currency: normalized,
	}
}

func (m Money) Cents() int64 {
	return m.cents
}

func (m Money) Currency() string {
	if m.currency == "" {
		return DefaultCurrency
	}
	return m.currency
}

func (m Money) Add(other Money) Money {
	return Money{
		cents:    m.cents + other.cents,
		currency: m.Currency(),
	}
}

func (m Money) Sub(other Money) Money {
	return Money{
		cents:    m.cents - other.cents,
		currency: m.Currency(),
	}
}

func (m Money) IsPositive() bool {
	return m.cents > 0
}

func (m Money) MarshalJSON() ([]byte, error) {
	return []byte(strconv.FormatInt(m.cents, 10)), nil
}

func (m *Money) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return fmt.Errorf("money is required")
	}
	if bytes.ContainsAny(trimmed, ".eE") {
		return fmt.Errorf("money must be integer cents")
	}

	var cents int64
	if err := json.Unmarshal(trimmed, &cents); err != nil {
		return fmt.Errorf("money must be integer cents: %w", err)
	}
	m.cents = cents
	m.currency = DefaultCurrency
	return nil
}

func normalizeCurrency(value string) string {
	return strings.ToUpper(strings.TrimSpace(value))
}
