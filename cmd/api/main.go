package main

import (
	"ledger-interview/internal/application"
	api "ledger-interview/internal/infra/http"
	"ledger-interview/internal/infra/memory"
	"ledger-interview/internal/platform/id"
	"log"
)

func main() {
	accountRepo := memory.NewAccountRepository()
	transactionRepo := memory.NewTransactionRepository()
	idempotencyStore := memory.NewTransactionIdempotencyStore()
	idGenerator := id.NewUUIDGenerator()

	accountService := application.NewAccountService(accountRepo, idGenerator)
	transactionService := application.NewTransactionService(accountRepo, transactionRepo, idempotencyStore, idGenerator)

	router := api.NewRouter(accountService, transactionService)
	if err := router.Run(":5000"); err != nil {
		log.Fatal(err)
	}
}
