# Fiat Payment Gateway

A Go-based, multi-merchant payment gateway foundation with a local browser dashboard and PostgreSQL persistence.

> **Current stage: local development.** This project currently creates and retrieves payment-intent records. It does not process card payments, initiate bank transfers, settle funds, hold customer balances, or move money.

The gateway is a separate application from the legacy blockchain prototype in `Complete_GO_Blockchain/`. That prototype is not imported, exposed, or used to authorise, clear, or settle fiat payments.

![Gateway architecture](docs/images/gateway-architecture.svg)

## Contents

- [Overview](#overview)
- [Dashboard](#dashboard)
- [Architecture](#architecture)
- [Implemented capabilities](#implemented-capabilities)
- [API reference](#api-reference)
- [Data model](#data-model)
- [Run locally](#run-locally)
- [Run tests](#run-tests)
- [Security considerations](#security-considerations)
- [Current limitations and roadmap](#current-limitations-and-roadmap)
- [Project structure](#project-structure)

## Overview

The gateway provides a foundation for merchant-facing payment APIs. Merchants authenticate with API keys, create payment intents, and retrieve only payment intents belonging to their own merchant account.

**Technology stack**

| Layer | Technology |
| --- | --- |
| API | Go, standard `net/http` |
| Database | PostgreSQL 16 |
| Database driver/pool | pgx/v5 |
| Local runtime | Docker Compose |
| Dashboard | Embedded HTML, CSS and JavaScript |
| Configuration | Environment variables |

## Dashboard

The Go API serves the local dashboard at **[http://localhost:8080/](http://localhost:8080/)**. It is embedded into the Go binary, so there is no separate frontend server or JavaScript build step.

![Gateway Console preview](docs/images/dashboard-preview.svg)

The dashboard provides:

- API liveness and database readiness indicators.
- Merchant API-key entry for authenticated requests.
- Payment-intent creation with amount, currency, merchant reference, description and JSON metadata.
- Payment-intent retrieval by ID.
- Formatted API responses to support local debugging.

The API key is kept in page memory while the page is open. The dashboard does not intentionally persist it in local storage or cookies. It sends the key only to the configured gateway origin. Clear the key when finished, and never use production credentials in this development interface.

**Important:** creating a payment intent creates a database record only. It does not charge a card or move funds.

## Architecture

![Gateway architecture diagram](docs/images/gateway-architecture.svg)

1. A merchant integration or the local dashboard sends an HTTP request to the Go API.
2. Protected endpoints authenticate the bearer API key and resolve its active merchant.
3. The payment-intent handler validates the request and enforces idempotency.
4. PostgreSQL stores merchant-scoped payment and idempotency data, together with audit events.
5. Retrieval queries include the authenticated merchant ID, preventing one merchant from retrieving another merchant's payment intent.

The dashboard is served by the same API process and uses the API's existing endpoints.

## Implemented capabilities

### Merchant authentication

- API keys are generated using the gateway's key-generation utility.
- Only a peppered HMAC digest is stored in PostgreSQL; the plaintext key is shown once by the provisioning CLI.
- Requests use `Authorization: Bearer <api-key>`.
- Authentication requires an active, non-revoked credential associated with an active merchant.
- Payment retrieval is scoped to the authenticated merchant.

### Payment intents

- Create a payment intent with a positive integer amount in minor currency units.
- Store a three-letter uppercase currency code, optional merchant reference, description and JSON metadata.
- Retrieve a payment intent by UUID.
- Return a not-found response when the payment does not belong to the authenticated merchant.

### Idempotency

- Payment-intent creation requires an `Idempotency-Key` header.
- Repeating the same key with the same request returns the stored response and original payment intent.
- Reusing the same key with a different request returns HTTP `409 Conflict`.
- Concurrent requests using the same merchant and idempotency key are protected by a database uniqueness constraint and transactional handling.

### Operational controls

- `GET /health/live` reports API liveness.
- `GET /health/ready` checks database connectivity.
- Responses include a request ID header.
- Payment-intent creation writes an audit event correlated with the request ID.
- Request validation rejects malformed JSON, unknown fields, invalid currency values and oversized input.

## API reference

Base URL for local development: `http://localhost:8080`

| Method | Endpoint | Authentication | Description |
| --- | --- | --- | --- |
| `GET` | `/health/live` | No | API liveness |
| `GET` | `/health/ready` | No | Database readiness |
| `POST` | `/v1/payment-intents` | Bearer API key | Create a payment intent |
| `GET` | `/v1/payment-intents/{id}` | Bearer API key | Retrieve a merchant-owned payment intent |

### Create a payment intent

Required headers:

- `Authorization: Bearer <MERCHANT_API_KEY>`
- `Content-Type: application/json`
- `Idempotency-Key: <unique-request-key>`

Example:

```sh
curl -i -X POST http://localhost:8080/v1/payment-intents \
  -H "Authorization: Bearer <MERCHANT_API_KEY>" \
  -H "Idempotency-Key: order-10001-attempt-1" \
  -H "Content-Type: application/json" \
  -d '{
    "amount_minor": 12500,
    "currency": "AED",
    "merchant_reference": "order-10001",
    "description": "Order 10001",
    "metadata": {
      "source": "merchant-checkout"
    }
  }'
```

Amounts are expressed in the currency's minor unit. For example, `12500` in AED represents AED 125.00. The API accepts an integer, not a decimal amount.

A successful create returns HTTP `201 Created` and a payment-intent object containing its ID and current status. Use the returned ID for retrieval.

### Retrieve a payment intent

```sh
curl -i http://localhost:8080/v1/payment-intents/<PAYMENT_INTENT_ID> \
  -H "Authorization: Bearer <MERCHANT_API_KEY>"
```

The authenticated merchant must own the payment intent. A payment belonging to another merchant is not disclosed and follows the not-found path.

### Health checks

```sh
curl -i http://localhost:8080/health/live
curl -i http://localhost:8080/health/ready
```

Expected successful response bodies:

```json
{"status":"alive"}
```

```json
{"status":"ready"}
```

## Data model

The initial PostgreSQL schema includes:

| Table | Responsibility |
| --- | --- |
| `merchants` | Merchant identity, status and default currency |
| `merchant_api_credentials` | Merchant API-key prefixes, digests and revocation status |
| `payment_intents` | Merchant-owned payment records and metadata |
| `idempotency_records` | Request hashes, saved responses, resource IDs and expiry |
| `payment_attempts` | Foundation for provider payment attempts |
| `webhook_events` | Foundation for provider webhook event storage |
| `audit_events` | Merchant activity and request correlation |

The `payment_attempts` and `webhook_events` tables are schema foundations; complete provider processing and webhook workflows are not yet implemented.

## Run locally

### Prerequisites

- Go (the module declares its Go version in `go.mod`).
- Docker Desktop with Docker Compose.
- Git.
- `curl` for API smoke tests.

### 1. Enter the gateway directory

```sh
cd ~/Not-so-smart-contracts/gateway
```

### 2. Configure the environment

```sh
cp .env.example .env
openssl rand -hex 32
```

Copy the generated random value into `API_KEY_PEPPER` in `.env`. Keep the `.env` file local; it must not be committed.

The Compose configuration uses a local-only PostgreSQL password and exposes PostgreSQL on host port `5433`, while the API is exposed on port `8080`.

### 3. Build and start the services

```sh
docker compose up --build -d
docker compose ps
```

Check the service health:

```sh
curl -i http://localhost:8080/health/live
curl -i http://localhost:8080/health/ready
```

Open the dashboard:

**[http://localhost:8080/](http://localhost:8080/)**

### 4. Provision a local development merchant

The provisioning command creates a merchant with `pending` status and prints the generated API key once. Load the local environment first:

```sh
set -a
source .env
set +a

MERCHANT_LEGAL_NAME="Example Trading LLC" \
MERCHANT_DISPLAY_NAME="Example Store" \
go run ./cmd/provision-merchant
```

For local development only, activate that merchant after provisioning:

```sh
docker compose exec db psql -U gateway -d gateway \
  -c "UPDATE merchants SET status = 'active' WHERE display_name = 'Example Store';"
```

Use the API key printed by the provisioning command in the dashboard. Store it securely; do not add it to source control, screenshots, issue reports or logs.

For an existing active merchant, the repository also contains a key-issuing utility. Review its configured merchant ID and output path before running it. It writes the plaintext key to a local file with restrictive permissions and refuses to overwrite an existing file.

### 5. Inspect logs and stop services

```sh
docker compose logs --tail=100 api
docker compose logs --tail=100 db
docker compose down
```

Stopping the services with `docker compose down` does not remove the named PostgreSQL volume. Do not use `docker compose down -v` unless you intentionally want to delete local database data.

## Run tests

From `gateway/`:

```sh
go test ./... -count=1
go test -race ./... -count=1
```

The test suite includes authentication, payment-intent request validation, idempotency behavior, request-ID middleware, dashboard route coverage and merchant-scoped retrieval query checks.

The merchant-isolation unit tests verify that the lookup query is scoped by merchant ID and that the not-found path is returned for a payment owned by another merchant. They are not a substitute for a live two-merchant PostgreSQL end-to-end test.

## Security considerations

- Never commit `.env`, plaintext API keys, database credentials or local key files.
- Use a strong, random `API_KEY_PEPPER`; keep it outside source control.
- Store only keyed digests of API secrets, not plaintext keys.
- Revoke credentials that are exposed or no longer required.
- Use TLS, secret management, access controls and monitored key rotation in any hosted environment.
- The dashboard is a local development tool, not a production administration console. It has no production user login, session management, role-based access control or CSRF protection.
- Do not submit real cardholder data or sensitive customer information to this prototype.
- Before production, complete threat modelling, independent security testing, privacy review, PCI DSS scope assessment and provider certification.

## Current limitations and roadmap

The current implementation is a payment-intent and merchant-authentication foundation, not a production payment processor.

| Area | Current status | Next work |
| --- | --- | --- |
| Merchant API authentication | Implemented | Key rotation, revocation workflow and operational tooling |
| Merchant-scoped payment intents | Implemented | Full lifecycle and state-transition rules |
| Idempotency | Implemented for intent creation | Load and failure-recovery testing |
| Audit events | Creation event implemented | Broader event coverage and audit operations |
| Local dashboard | Implemented | Merchant administration and transaction list |
| Provider integration | Not implemented | PSP/acquirer adapter interface and sandbox integration |
| Payment methods | Not implemented | Provider-hosted/tokenised payment method flow |
| Webhooks | Schema foundation only | Signature verification, delivery, retries and replay controls |
| Reconciliation | Not implemented | Provider settlement matching and exception handling |
| Refunds and disputes | Not implemented | Provider-backed workflows |
| Deployment | Local Docker Compose | CI/CD, hosted environments, secrets, observability and disaster recovery |

Any real-money service must use appropriately licensed PSP, acquirer or banking partners. Obtain qualified UAE legal and regulatory advice on the exact business model, contracts, fees and licensing perimeter. A non-custodial design does not by itself establish a regulatory exemption.

## Project structure

```text
gateway/
├── cmd/
│   ├── api/                    # API server entry point
│   ├── issue-merchant-key/     # Existing merchant credential utility
│   └── provision-merchant/     # Merchant provisioning CLI
├── docs/
│   └── images/                 # README architecture and dashboard visuals
├── internal/
│   ├── auth/                   # API-key generation and hashing
│   ├── config/                 # Environment configuration
│   ├── database/               # PostgreSQL connection pool
│   └── httpapi/                # HTTP routes, middleware and handlers
│       └── web/                # Embedded dashboard HTML
├── migrations/                 # PostgreSQL schema migrations
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── README.md
```

## Contributing

Work on a feature branch, keep changes scoped, run both the normal and race-enabled Go test suites, and document any changes to API contracts or database migrations. Never include real credentials or customer payment data in commits or test fixtures.
