# UAE Fiat Gateway — Architecture Baseline

## Product boundary
The gateway is a merchant-facing orchestration layer. Funds are processed and settled by contracted, appropriately licensed PSPs, acquirers, and banks. The gateway must not hold customer funds, maintain stored-value balances, or control payout accounts.

The blockchain prototype is a separate educational codebase, not a fiat ledger, payment rail, settlement engine, or source of payment status.

## Initial modules
1. Merchant identity and credentials.
2. Payment intent lifecycle and idempotency.
3. Provider capability registry and adapters.
4. Payment attempt orchestration.
5. Signed webhook ingestion and deduplication.
6. Reconciliation, refunds, disputes, and audit.

Start as a modular monolith; split services only when scale, isolation, or team ownership justifies the operational cost.

## Invariants
- Amounts are positive integer minor units and use an ISO 4217 currency.
- Browser redirects are not proof of payment.
- Signed provider webhooks and provider-side reconciliation establish asynchronous outcomes.
- Resolve ambiguous provider timeouts before attempting another provider; never blindly fail over and risk duplicate charges.
- Every request is authenticated and tenant-scoped.
- Idempotency keys are unique per merchant and bound to a canonical request hash.
- State transitions are validated and committed atomically.
- Provider events are signature-verified, deduplicated, and auditable.
- Do not collect or store PAN/CVV; use hosted/tokenised payment components and confirm PCI scope with a QSA.

## Provider routing
Use a provider-neutral adapter while retaining provider-specific capabilities. Check merchant eligibility, method, currency, geography, provider health, commercial terms, and regulatory constraints before dispatch.

## Production gates
UAE legal/regulatory assessment; signed PSP/acquirer agreements; PCI DSS scope determination; privacy/data-residency assessment; secure secrets and rotation; rate limiting/WAF; threat model; independent penetration test; incident response and reconciliation runbooks; provider certification; tested backup/restore.
