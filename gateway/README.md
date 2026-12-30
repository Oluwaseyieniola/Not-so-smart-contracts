# Fiat Payment Gateway Foundation

A separate Go service. The legacy blockchain prototype in `Complete_GO_Blockchain/` is not imported, exposed, or used to authorise, clear, or settle fiat payments.

## Current scope
- HTTP liveness and PostgreSQL readiness endpoints.
- PostgreSQL connection pool and initial operational schema.
- Merchant-scoped payment intents, provider attempts, idempotency records, webhook deduplication, and audit events.
- Integer minor-unit monetary amounts.

## Run locally
From this directory:
```sh
cp .env.example .env
docker compose up --build
```
Check `http://localhost:8080/health/live` and `http://localhost:8080/health/ready`. PostgreSQL is exposed on host port 5433. The compose password is development-only.

## Not yet implemented
No live payment acceptance or provider routing is enabled. Merchant authentication, payment state transitions, idempotency enforcement, provider adapters, signed webhook processing, reconciliation, and operational controls are required before enabling payment endpoints.

## UAE production gates
Use appropriately licensed PSP/acquirer/bank partners. Obtain UAE legal and regulatory advice on the exact activity, contracts, fee model, data flows, and licensing perimeter. Non-custodial architecture alone is not a regulatory exemption. Complete PCI DSS scope assessment, privacy review, threat modelling, independent penetration testing, incident response, reconciliation runbooks, and provider certification before production.
