package http

import (
	"errors"
	"ledger-interview/internal/application"
	"ledger-interview/internal/domain"
	nethttp "net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	accounts     *application.AccountService
	transactions *application.TransactionService
}

func NewHandler(accounts *application.AccountService, transactions *application.TransactionService) *Handler {
	return &Handler{accounts: accounts, transactions: transactions}
}

func (h *Handler) Register(router *gin.Engine) {
	router.POST("/accounts", h.createAccount)
	router.GET("/accounts/:id", h.getAccount)
	router.POST("/transactions", h.createTransaction)
}

type createAccountRequest struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Balance   int64  `json:"balance"`
	Direction string `json:"direction" binding:"required"`
}

type accountResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name,omitempty"`
	Balance   int64  `json:"balance"`
	Direction string `json:"direction"`
}

func newAccountResponse(account domain.Account) accountResponse {
	return accountResponse{
		ID:        account.ID,
		Name:      account.Name,
		Balance:   account.Balance.Cents(),
		Direction: string(account.Direction),
	}
}

func (h *Handler) createAccount(c *gin.Context) {
	var req createAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, nethttp.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	account, err := h.accounts.Create(application.CreateAccountInput{
		ID:        req.ID,
		Name:      req.Name,
		Balance:   domain.NewMoneyFromCents(req.Balance),
		Direction: req.Direction,
	})
	if err != nil {
		writeMappedError(c, err)
		return
	}
	c.JSON(nethttp.StatusCreated, newAccountResponse(account))
}

func (h *Handler) getAccount(c *gin.Context) {
	account, err := h.accounts.Get(c.Param("id"))
	if err != nil {
		writeMappedError(c, err)
		return
	}
	c.JSON(nethttp.StatusOK, newAccountResponse(account))
}

type createTransactionRequest struct {
	ID             string                   `json:"id"`
	Name           string                   `json:"name"`
	IdempotencyKey string                   `json:"idempotency_key"`
	Entries        []createTransactionEntry `json:"entries" binding:"required"`
}

type createTransactionEntry struct {
	ID        string `json:"id"`
	AccountID string `json:"account_id" binding:"required"`
	Direction string `json:"direction" binding:"required"`
	Amount    int64  `json:"amount" binding:"required"`
}

type transactionEntryResponse struct {
	ID        string `json:"id"`
	AccountID string `json:"account_id"`
	Direction string `json:"direction"`
	Amount    int64  `json:"amount"`
}

type transactionResponse struct {
	ID      string                     `json:"id"`
	Name    string                     `json:"name,omitempty"`
	Entries []transactionEntryResponse `json:"entries"`
}

func newTransactionResponse(transaction domain.Transaction) transactionResponse {
	entries := make([]transactionEntryResponse, 0, len(transaction.Entries))
	for _, entry := range transaction.Entries {
		entries = append(entries, transactionEntryResponse{
			ID:        entry.ID,
			AccountID: entry.AccountID,
			Direction: string(entry.Direction),
			Amount:    entry.Amount.Cents(),
		})
	}

	return transactionResponse{
		ID:      transaction.ID,
		Name:    transaction.Name,
		Entries: entries,
	}
}

func (r createTransactionRequest) toInput() application.CreateTransactionInput {
	entries := make([]application.CreateEntryInput, 0, len(r.Entries))
	for _, entry := range r.Entries {
		entries = append(entries, application.CreateEntryInput{
			ID:        entry.ID,
			AccountID: entry.AccountID,
			Direction: entry.Direction,
			Amount:    domain.NewMoneyFromCents(entry.Amount),
		})
	}

	return application.CreateTransactionInput{
		ID:             r.ID,
		Name:           r.Name,
		IdempotencyKey: r.IdempotencyKey,
		Entries:        entries,
	}
}

func (h *Handler) createTransaction(c *gin.Context) {
	var req createTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, nethttp.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	tx, err := h.transactions.Create(req.toInput())
	if err != nil {
		writeMappedError(c, err)
		return
	}
	c.JSON(nethttp.StatusCreated, newTransactionResponse(tx))
}

func writeMappedError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, application.ErrNotFound):
		writeError(c, nethttp.StatusNotFound, "not_found", err.Error())
	case errors.Is(err, application.ErrAlreadyExist):
		writeError(c, nethttp.StatusConflict, "already_exists", err.Error())
	case errors.Is(err, domain.ErrUnbalancedTransaction), errors.Is(err, domain.ErrMissingEntries), errors.Is(err, domain.ErrInvalidAmount), errors.Is(err, domain.ErrInvalidDirection):
		writeError(c, nethttp.StatusUnprocessableEntity, "domain_validation", err.Error())
	default:
		writeError(c, nethttp.StatusBadRequest, "bad_request", err.Error())
	}
}

func writeError(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{
		"error": gin.H{
			"code":    code,
			"message": message,
		},
	})
}
