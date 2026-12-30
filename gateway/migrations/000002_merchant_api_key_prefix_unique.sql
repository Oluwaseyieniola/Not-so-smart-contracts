-- Prevent ambiguous API-key prefix lookup during authentication.
CREATE UNIQUE INDEX merchant_api_credentials_active_prefix_unique
    ON merchant_api_credentials (key_prefix)
    WHERE status = 'active' AND revoked_at IS NULL;
