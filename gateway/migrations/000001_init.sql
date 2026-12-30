-- Operational schema only. Amounts are integer minor units; no stored-value accounts.
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE TABLE merchants (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 legal_name TEXT NOT NULL,
 display_name TEXT NOT NULL,
 status TEXT NOT NULL CHECK (status IN ('pending','active','suspended','closed')),
 default_currency CHAR(3) NOT NULL DEFAULT 'AED',
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE merchant_api_credentials (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 merchant_id UUID NOT NULL REFERENCES merchants(id),
 key_prefix TEXT NOT NULL,
 secret_hash BYTEA NOT NULL,
 status TEXT NOT NULL CHECK (status IN ('active','revoked')),
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 revoked_at TIMESTAMPTZ
);
CREATE INDEX merchant_api_credentials_merchant_idx ON merchant_api_credentials(merchant_id);
CREATE TABLE payment_intents (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 merchant_id UUID NOT NULL REFERENCES merchants(id),
 merchant_reference TEXT,
 amount_minor BIGINT NOT NULL CHECK (amount_minor > 0),
 currency CHAR(3) NOT NULL,
 status TEXT NOT NULL CHECK (status IN ('created','requires_payment_method','processing','succeeded','failed','cancelled')),
 description TEXT,
 metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX payment_intents_merchant_created_idx ON payment_intents(merchant_id,created_at DESC);
CREATE TABLE idempotency_records (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 merchant_id UUID NOT NULL REFERENCES merchants(id),
 idempotency_key TEXT NOT NULL,
 request_hash BYTEA NOT NULL,
 response_status INTEGER,
 response_body JSONB,
 resource_id UUID,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 expires_at TIMESTAMPTZ NOT NULL,
 UNIQUE (merchant_id,idempotency_key)
);
CREATE TABLE payment_attempts (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 payment_intent_id UUID NOT NULL REFERENCES payment_intents(id),
 provider TEXT NOT NULL,
 provider_reference TEXT,
 status TEXT NOT NULL CHECK (status IN ('created','submitted','pending','authorized','captured','failed','unknown')),
 amount_minor BIGINT NOT NULL CHECK (amount_minor > 0),
 currency CHAR(3) NOT NULL,
 request_reference TEXT NOT NULL,
 response_code TEXT,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 UNIQUE (provider,request_reference)
);
CREATE INDEX payment_attempts_intent_idx ON payment_attempts(payment_intent_id);
CREATE TABLE webhook_events (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 provider TEXT NOT NULL,
 provider_event_id TEXT NOT NULL,
 event_type TEXT NOT NULL,
 payload JSONB NOT NULL,
 signature_verified BOOLEAN NOT NULL DEFAULT false,
 processed_at TIMESTAMPTZ,
 received_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 UNIQUE (provider,provider_event_id)
);
CREATE TABLE audit_events (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 merchant_id UUID REFERENCES merchants(id),
 actor_type TEXT NOT NULL,
 actor_id TEXT,
 action TEXT NOT NULL,
 resource_type TEXT NOT NULL,
 resource_id TEXT,
 correlation_id TEXT,
 details JSONB NOT NULL DEFAULT '{}'::jsonb,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX audit_events_merchant_created_idx ON audit_events(merchant_id,created_at DESC);
