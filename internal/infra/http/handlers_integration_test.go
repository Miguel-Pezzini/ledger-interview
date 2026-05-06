package http

import (
	"bytes"
	"encoding/json"
	"ledger-interview/internal/application"
	"ledger-interview/internal/infra/memory"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type fixedIDGen struct {
	ids []string
}

func (g *fixedIDGen) NewID() string {
	if len(g.ids) == 0 {
		return "fixed-id"
	}
	id := g.ids[0]
	g.ids = g.ids[1:]
	return id
}

func buildTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)

	accountRepo := memory.NewAccountRepository()
	transactionRepo := memory.NewTransactionRepository()
	idempotencyStore := memory.NewTransactionIdempotencyStore()
	ids := &fixedIDGen{ids: []string{"acc-1", "acc-2", "entry-1", "entry-2", "tx-1"}}

	accountService := application.NewAccountService(accountRepo, ids)
	transactionService := application.NewTransactionService(accountRepo, transactionRepo, idempotencyStore, ids)
	return NewRouter(accountService, transactionService)
}

func TestAccountsAndTransactionsFlow(t *testing.T) {
	t.Parallel()
	router := buildTestRouter()

	createDebitAccountBody := `{"name":"cash","direction":"debit"}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(createDebitAccountBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}

	var debitAccount map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &debitAccount); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	createCreditAccountBody := `{"name":"liability","direction":"credit"}`
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(createCreditAccountBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	var creditAccount map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &creditAccount); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	txBody := map[string]any{
		"name": "fund movement",
		"entries": []map[string]any{
			{
				"account_id": debitAccount["id"],
				"direction":  "debit",
				"amount":     100,
			},
			{
				"account_id": creditAccount["id"],
				"direction":  "credit",
				"amount":     100,
			},
		},
	}
	raw, _ := json.Marshal(txBody)
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewBuffer(raw))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/accounts/"+debitAccount["id"].(string), nil)
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var updatedDebit map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &updatedDebit); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if updatedDebit["balance"].(float64) != 100 {
		t.Fatalf("expected debit account balance 100, got %v", updatedDebit["balance"])
	}
}

func TestUnbalancedTransactionReturns422(t *testing.T) {
	t.Parallel()
	router := buildTestRouter()

	for _, body := range []string{
		`{"name":"cash","direction":"debit"}`,
		`{"name":"liability","direction":"credit"}`,
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("setup expected 201, got %d", rec.Code)
		}
	}

	txBody := `{"entries":[{"account_id":"acc-1","direction":"debit","amount":100},{"account_id":"acc-2","direction":"credit","amount":50}]}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewBufferString(txBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestGetAccountNotFoundReturns404(t *testing.T) {
	t.Parallel()
	router := buildTestRouter()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/accounts/missing", nil)
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}
