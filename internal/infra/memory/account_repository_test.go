package memory

import (
	"fmt"
	"ledger-interview/internal/domain"
	"sync"
	"testing"
)

func TestAccountRepositoryConcurrentCreate(t *testing.T) {
	t.Parallel()
	repo := NewAccountRepository()

	const workers = 25
	wg := sync.WaitGroup{}
	wg.Add(workers)

	for i := range workers {
		go func(idx int) {
			defer wg.Done()
			_ = repo.Create(domain.Account{
				ID:        fmt.Sprintf("acc-%d", idx),
				Direction: domain.Debit,
			})
		}(i)
	}
	wg.Wait()

	for i := range workers {
		if _, err := repo.GetByID(fmt.Sprintf("acc-%d", i)); err != nil {
			t.Fatalf("expected account acc-%d to exist, got err=%v", i, err)
		}
	}
}
