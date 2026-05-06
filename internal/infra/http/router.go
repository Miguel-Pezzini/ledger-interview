package http

import (
	"ledger-interview/internal/application"

	"github.com/gin-gonic/gin"
)

func NewRouter(accountService *application.AccountService, transactionService *application.TransactionService) *gin.Engine {
	router := gin.Default()
	handler := NewHandler(accountService, transactionService)
	handler.Register(router)
	return router
}
