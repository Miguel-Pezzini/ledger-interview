# Ledger Interview (Go Version)

This project implements the ledger challenge in Go with a layered architecture, in-memory storage, and TDD-oriented tests.

Although `challenge.md` asks for a TypeScript/Node.js implementation, this solution was implemented in Go for ease and familiarity during development.

## Stack

- Go 1.25+
- Gin (`github.com/gin-gonic/gin`)
- In-memory repositories with mutex protection

## Architecture

- `cmd/api/main.go`: application entrypoint and dependency wiring.
- `internal/domain`: core business rules (directions, entries, transactions, account balance updates).
- `internal/application`: use-cases/services (`CreateAccount`, `GetAccount`, `CreateTransaction`).
- `internal/ports`: repository interfaces.
- `internal/infra/memory`: in-memory repository implementations.
- `internal/infra/http`: Gin routes and handlers.
- `internal/platform/id`: UUID generator adapter.

## Business Rules Enforced

- Account direction must be `debit` or `credit`.
- Entries must have positive amount and valid direction.
- Transactions require at least two entries.
- Transactions must be balanced (`sum(debit) == sum(credit)`).
- Applying an entry:
  - same direction as account -> add amount
  - opposite direction -> subtract amount

## API

- `POST /accounts`
- `GET /accounts/:id`
- `POST /transactions`

### Note on amounts

`amount` and `balance` are integer cents (`int64`) in this implementation.

## Run

```bash
go mod tidy
go run ./cmd/api
```

Server starts on `:5000`.

## Test

```bash
go test ./...
```

Current tests include:
- domain unit tests
- application/use-case tests
- HTTP integration tests with `httptest`
- basic repository concurrency safety test

## Example Requests

Create account:

```bash
curl --request POST \
  --url http://localhost:5000/accounts \
  --header 'Content-Type: application/json' \
  --data '{"name":"cash","direction":"debit"}'
```

Create transaction:

```bash
curl --request POST \
  --url http://localhost:5000/transactions \
  --header 'Content-Type: application/json' \
  --data '{
    "name": "transfer",
    "entries": [
      {"account_id":"<debit-account-id>","direction":"debit","amount":100},
      {"account_id":"<credit-account-id>","direction":"credit","amount":100}
    ]
  }'
```
