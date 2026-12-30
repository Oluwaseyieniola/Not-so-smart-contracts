package httpapi

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/Oluwaseyieniola/Not-so-smart-contracts/gateway/internal/auth"
)

type merchantContextKey struct{}

func merchantIDFromContext(ctx context.Context) string {
	value, _ := ctx.Value(merchantContextKey{}).(string)
	return value
}

func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const bearerPrefix = "Bearer "
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, bearerPrefix) {
			writeAPIError(w, http.StatusUnauthorized, "unauthorized", "A valid merchant API key is required.")
			return
		}
		keyPrefix, secret, err := auth.ParseAPIKey(strings.TrimSpace(strings.TrimPrefix(header, bearerPrefix)))
		if err != nil {
			writeAPIError(w, http.StatusUnauthorized, "unauthorized", "A valid merchant API key is required.")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		var merchantID string
		var storedDigest []byte
		err = s.db.QueryRow(ctx, `
			SELECT m.id::text, c.secret_hash
			FROM merchant_api_credentials c
			JOIN merchants m ON m.id = c.merchant_id
			WHERE c.key_prefix = $1
			  AND c.status = 'active'
			  AND c.revoked_at IS NULL
			  AND m.status = 'active'
			LIMIT 1
		`, keyPrefix).Scan(&merchantID, &storedDigest)
		if err != nil || !auth.EqualDigest(storedDigest, auth.HashSecret(s.pepper, secret)) {
			writeAPIError(w, http.StatusUnauthorized, "unauthorized", "A valid merchant API key is required.")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), merchantContextKey{}, merchantID)))
	})
}
