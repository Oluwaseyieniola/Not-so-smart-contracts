package httpapi

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

// isolationQueryRower captures the SQL and arguments used by loadPaymentIntent.
type isolationQueryRower struct {
	query string
	args  []any
	row   pgx.Row
}

func (q *isolationQueryRower) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	q.query = query
	q.args = append([]any(nil), args...)
	return q.row
}

type isolationErrorRow struct {
	err error
}

func (r isolationErrorRow) Scan(...any) error {
	return r.err
}

func TestLoadPaymentIntentScopesLookupToAuthenticatedMerchant(t *testing.T) {
	const (
		authenticatedMerchantID = "ea51153b-71c5-4883-9532-65c764c3a500"
		otherMerchantPaymentID  = "1d34e848-c996-48c3-bba2-ba0bfdd92783"
	)

	queryer := &isolationQueryRower{
		row: isolationErrorRow{err: pgx.ErrNoRows},
	}

	_, err := loadPaymentIntent(
		context.Background(),
		queryer,
		authenticatedMerchantID,
		otherMerchantPaymentID,
	)
	if err != pgx.ErrNoRows {
		t.Fatalf("loadPaymentIntent() error = %v, want %v", err, pgx.ErrNoRows)
	}

	normalizedQuery := strings.Join(strings.Fields(queryer.query), " ")
	if !strings.Contains(normalizedQuery, "WHERE merchant_id = $1 AND id::text = $2") {
		t.Fatalf("payment lookup is not explicitly merchant-scoped: %q", normalizedQuery)
	}

	if len(queryer.args) != 2 {
		t.Fatalf("query received %d arguments, want 2", len(queryer.args))
	}
	if got := queryer.args[0]; got != authenticatedMerchantID {
		t.Fatalf("merchant query argument = %v, want authenticated merchant %q", got, authenticatedMerchantID)
	}
	if got := queryer.args[1]; got != otherMerchantPaymentID {
		t.Fatalf("payment query argument = %v, want payment %q", got, otherMerchantPaymentID)
	}
}

func TestLoadPaymentIntentReturnsNotFoundForDifferentMerchant(t *testing.T) {
	queryer := &isolationQueryRower{
		row: isolationErrorRow{err: pgx.ErrNoRows},
	}

	_, err := loadPaymentIntent(
		context.Background(),
		queryer,
		"merchant-b",
		"payment-owned-by-merchant-a",
	)
	if err != pgx.ErrNoRows {
		t.Fatalf("cross-merchant lookup error = %v, want pgx.ErrNoRows", err)
	}
}
