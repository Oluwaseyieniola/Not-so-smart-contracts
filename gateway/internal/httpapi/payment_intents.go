package httpapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"
)

var (
	currencyPattern    = regexp.MustCompile(`^[A-Z]{3}$`)
	idempotencyPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,255}$`)
)

type createPaymentIntentRequest struct {
	AmountMinor       int64          `json:"amount_minor"`
	Currency          string         `json:"currency"`
	MerchantReference string         `json:"merchant_reference,omitempty"`
	Description       string         `json:"description,omitempty"`
	Metadata          map[string]any `json:"metadata,omitempty"`
}

type paymentIntent struct {
	ID                string          `json:"id"`
	MerchantReference string          `json:"merchant_reference,omitempty"`
	AmountMinor       int64           `json:"amount_minor"`
	Currency          string          `json:"currency"`
	Status            string          `json:"status"`
	Description       string          `json:"description,omitempty"`
	Metadata          json.RawMessage `json:"metadata"`
	CreatedAt         time.Time       `json:"created_at"`
}

func validateCreateRequest(req createPaymentIntentRequest) error {
	if req.AmountMinor <= 0 {
		return errors.New("amount_minor must be greater than zero")
	}
	if !currencyPattern.MatchString(req.Currency) {
		return errors.New("currency must be a three-letter uppercase ISO currency code")
	}
	if len(req.MerchantReference) > 128 {
		return errors.New("merchant_reference must not exceed 128 characters")
	}
	if len(req.Description) > 500 {
		return errors.New("description must not exceed 500 characters")
	}
	metadata := req.Metadata
	if metadata == nil {
		metadata = map[string]any{}
	}
	encoded, err := json.Marshal(metadata)
	if err != nil || len(encoded) > 8192 {
		return errors.New("metadata must be valid JSON and no larger than 8 KiB")
	}
	return nil
}

func decodeCreateRequest(w http.ResponseWriter, r *http.Request) (createPaymentIntentRequest, error) {
	var req createPaymentIntentRequest
	r.Body = http.MaxBytesReader(w, r.Body, 32*1024)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		return req, err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return req, errors.New("request body must contain exactly one JSON object")
	}
	if err := validateCreateRequest(req); err != nil {
		return req, err
	}
	if req.Metadata == nil {
		req.Metadata = map[string]any{}
	}
	return req, nil
}

func (s *Server) createPaymentIntent(w http.ResponseWriter, r *http.Request) {
	merchantID := merchantIDFromContext(r.Context())
	idempotencyKey := r.Header.Get("Idempotency-Key")
	if !idempotencyPattern.MatchString(idempotencyKey) {
		writeAPIError(w, http.StatusBadRequest, "invalid_idempotency_key", "Provide an Idempotency-Key containing 1–255 letters, numbers, dots, underscores, colons, or hyphens.")
		return
	}
	req, err := decodeCreateRequest(w, r)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_request", "The payment-intent request is invalid.")
		return
	}
	canonical, err := json.Marshal(req)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_request", "The payment-intent request is invalid.")
		return
	}
	requestHash := sha256.Sum256(canonical)
	metadata, _ := json.Marshal(req.Metadata)

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		slog.Error("begin payment-intent transaction", "error", err)
		writeAPIError(w, http.StatusInternalServerError, "internal_error", "Unable to create payment intent.")
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		INSERT INTO idempotency_records (merchant_id, idempotency_key, request_hash, expires_at)
		VALUES ($1, $2, $3, now() + interval '24 hours')
		ON CONFLICT (merchant_id, idempotency_key) DO NOTHING
	`, merchantID, idempotencyKey, requestHash[:])
	if err != nil {
		slog.Error("reserve idempotency key", "error", err)
		writeAPIError(w, http.StatusInternalServerError, "internal_error", "Unable to create payment intent.")
		return
	}

	if tag.RowsAffected() == 0 {
		var previousHash []byte
		var resourceID *string
		var expiresAt time.Time
		var responseStatus *int
		var responseBody []byte
		err = tx.QueryRow(ctx, `
			SELECT request_hash, resource_id::text, expires_at, response_status, response_body
			FROM idempotency_records
			WHERE merchant_id = $1 AND idempotency_key = $2
			FOR UPDATE
		`, merchantID, idempotencyKey).Scan(&previousHash, &resourceID, &expiresAt, &responseStatus, &responseBody)
		if err != nil {
			slog.Error("read idempotency record", "error", err)
			writeAPIError(w, http.StatusInternalServerError, "internal_error", "Unable to create payment intent.")
			return
		}
		if time.Now().Before(expiresAt) {
			if !bytes.Equal(previousHash, requestHash[:]) {
				writeAPIError(w, http.StatusConflict, "idempotency_conflict", "This Idempotency-Key was already used with a different request.")
				return
			}
			if resourceID == nil {
				writeAPIError(w, http.StatusConflict, "idempotency_in_progress", "A request with this Idempotency-Key is still being processed.")
				return
			}
			if len(responseBody) == 0 || responseStatus == nil {
				writeAPIError(w, http.StatusConflict, "idempotency_incomplete", "The stored idempotency response is incomplete; contact support.")
				return
			}
			if err := tx.Commit(ctx); err != nil {
				slog.Error("commit idempotent replay", "error", err)
				writeAPIError(w, http.StatusInternalServerError, "internal_error", "Unable to retrieve payment intent.")
				return
			}
			writeJSON(w, *responseStatus, json.RawMessage(responseBody))
			return
		}
		_, err = tx.Exec(ctx, `
			UPDATE idempotency_records
			SET request_hash = $3, resource_id = NULL, response_status = NULL,
			    response_body = NULL, created_at = now(), expires_at = now() + interval '24 hours'
			WHERE merchant_id = $1 AND idempotency_key = $2
		`, merchantID, idempotencyKey, requestHash[:])
		if err != nil {
			slog.Error("renew expired idempotency key", "error", err)
			writeAPIError(w, http.StatusInternalServerError, "internal_error", "Unable to create payment intent.")
			return
		}
	}

	var result paymentIntent
	var resultMetadata []byte
	err = tx.QueryRow(ctx, `
		INSERT INTO payment_intents
			(merchant_id, merchant_reference, amount_minor, currency, status, description, metadata)
		VALUES ($1, NULLIF($2, ''), $3, $4, 'created', NULLIF($5, ''), $6::jsonb)
		RETURNING id::text, COALESCE(merchant_reference, ''), amount_minor, currency,
		          status, COALESCE(description, ''), metadata, created_at
	`, merchantID, req.MerchantReference, req.AmountMinor, req.Currency, req.Description, string(metadata)).
		Scan(&result.ID, &result.MerchantReference, &result.AmountMinor, &result.Currency,
			&result.Status, &result.Description, &resultMetadata, &result.CreatedAt)
	result.Metadata = json.RawMessage(resultMetadata)
	if err != nil {
		slog.Error("insert payment intent", "error", err)
		writeAPIError(w, http.StatusInternalServerError, "internal_error", "Unable to create payment intent.")
		return
	}
	responseBody, err := json.Marshal(result)
	if err != nil {
		slog.Error("marshal payment-intent response", "error", err)
		writeAPIError(w, http.StatusInternalServerError, "internal_error", "Unable to create payment intent.")
		return
	}
	_, err = tx.Exec(ctx, `
		UPDATE idempotency_records
		SET resource_id = $3, response_status = 201, response_body = $4::jsonb
		WHERE merchant_id = $1 AND idempotency_key = $2
	`, merchantID, idempotencyKey, result.ID, string(responseBody))
	if err != nil {
		slog.Error("complete idempotency record", "error", err)
		writeAPIError(w, http.StatusInternalServerError, "internal_error", "Unable to create payment intent.")
		return
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO audit_events (merchant_id, actor_type, actor_id, action, resource_type, resource_id, correlation_id)
		VALUES ($1, 'merchant', $4, 'payment_intent.created', 'payment_intent', $2, $3)
	`, merchantID, result.ID, requestIDFromContext(r.Context()), merchantID)
	if err != nil {
		slog.Error("write payment-intent audit event", "error", err)
		writeAPIError(w, http.StatusInternalServerError, "internal_error", "Unable to create payment intent.")
		return
	}
	if err := tx.Commit(ctx); err != nil {
		slog.Error("commit payment intent", "error", err)
		writeAPIError(w, http.StatusInternalServerError, "internal_error", "Unable to create payment intent.")
		return
	}
	w.Header().Set("Location", "/v1/payment-intents/"+result.ID)
	writeJSON(w, http.StatusCreated, result)
}

func (s *Server) getPaymentIntent(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	result, err := loadPaymentIntent(ctx, s.db, merchantIDFromContext(r.Context()), r.PathValue("id"))
	if errors.Is(err, pgx.ErrNoRows) {
		writeAPIError(w, http.StatusNotFound, "not_found", "Payment intent was not found.")
		return
	}
	if err != nil {
		slog.Error("retrieve payment intent", "error", err)
		writeAPIError(w, http.StatusInternalServerError, "internal_error", "Unable to retrieve payment intent.")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

type queryRower interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func loadPaymentIntent(ctx context.Context, q queryRower, merchantID, intentID string) (paymentIntent, error) {
	var result paymentIntent
	var resultMetadata []byte
	err := q.QueryRow(ctx, `
		SELECT id::text, COALESCE(merchant_reference, ''), amount_minor, currency,
		       status, COALESCE(description, ''), metadata, created_at
		FROM payment_intents
		WHERE merchant_id = $1 AND id::text = $2
	`, merchantID, intentID).Scan(&result.ID, &result.MerchantReference, &result.AmountMinor,
		&result.Currency, &result.Status, &result.Description, &resultMetadata, &result.CreatedAt)
	result.Metadata = json.RawMessage(resultMetadata)
	return result, err
}

func writeAPIError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}
