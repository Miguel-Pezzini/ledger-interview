package application

import (
	"ledger-interview/internal/domain"
	"ledger-interview/internal/ports"
)

type IDGenerator interface {
	NewID() string
}

type AccountService struct {
	accounts ports.AccountRepository
	ids      IDGenerator
}

func NewAccountService(accounts ports.AccountRepository, ids IDGenerator) *AccountService {
	return &AccountService{accounts: accounts, ids: ids}
}

type CreateAccountInput struct {
	ID        string
	Name      string
	Balance   domain.Money
	Direction string
}

func (s *AccountService) Create(input CreateAccountInput) (domain.Account, error) {
	direction, err := domain.ParseDirection(input.Direction)
	if err != nil {
		return domain.Account{}, err
	}
	id := input.ID
	if id == "" {
		id = s.ids.NewID()
	}
	account, err := domain.NewAccount(id, input.Name, input.Balance, direction)
	if err != nil {
		return domain.Account{}, err
	}
	if err := s.accounts.Create(*account); err != nil {
		return domain.Account{}, err
	}
	return *account, nil
}

func (s *AccountService) Get(id string) (domain.Account, error) {
	account, err := s.accounts.GetByID(id)
	if err != nil {
		return domain.Account{}, err
	}
	return account, nil
}
