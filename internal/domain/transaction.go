package domain

type Transaction struct {
	ID      string  `json:"id"`
	Name    string  `json:"name,omitempty"`
	Entries []Entry `json:"entries"`
}

func (t Transaction) Validate() error {
	if len(t.Entries) < 2 {
		return ErrMissingEntries
	}

	debits := NewMoneyFromCents(0)
	credits := NewMoneyFromCents(0)
	for _, entry := range t.Entries {
		if err := entry.Validate(); err != nil {
			return err
		}
		if entry.Direction == Debit {
			debits = debits.Add(entry.Amount)
		}
		if entry.Direction == Credit {
			credits = credits.Add(entry.Amount)
		}
	}
	if debits.Cents() != credits.Cents() {
		return ErrUnbalancedTransaction
	}
	return nil
}
