package meter

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// TestFetchRequests_QueryError covers the branch where pool.Query itself
// returns an error. A context cancelled before the call is the cleanest way
// to trigger this without network manipulation: pgx refuses a cancelled
// context before opening a connection.
func TestFetchRequests_QueryError(t *testing.T) {
	pool := testMeterPool(t)
	a := NewAnchorer(pool)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // already cancelled

	_, err := a.fetchRequests(ctx, 1)
	if err == nil {
		t.Fatal("fetchRequests returned nil error for a cancelled context, want error")
	}
	if !strings.Contains(err.Error(), "meter: anchor: fetch requests for period") {
		t.Errorf("error = %v, want 'meter: anchor: fetch requests for period' prefix", err)
	}
}

// TestFetchRequests_ShortRequestID covers the branch that rejects a request
// whose request_id is not exactly 32 bytes. The DB schema uses BYTEA with no
// length constraint, so a direct INSERT with a short value is accepted by
// Postgres but rejected by fetchRequests when it tries to copy into [32]byte.
func TestFetchRequests_ShortRequestID(t *testing.T) {
	pool := testMeterPool(t)
	a := NewAnchorer(pool)

	var periodID int64
	err := pool.QueryRow(context.Background(), `
		INSERT INTO periods (operator, consumer, protocol, price_version, period_start, period_end, status, closed_at)
		VALUES ($1, $2, 'x402', 1, 1000, 1999, 'closed', now())
		RETURNING id`,
		testOperator, testConsumer,
	).Scan(&periodID)
	if err != nil {
		t.Fatalf("insert period: %v", err)
	}

	// Insert a request with a 4-byte request_id — shorter than the 32 bytes
	// fetchRequests expects when it copies into a [32]byte.
	shortID := []byte{0x01, 0x02, 0x03, 0x04}
	endpointHash := make([]byte, 32)
	amount := pgtype.Numeric{Int: big.NewInt(1000), Exp: 0, Valid: true}

	_, err = pool.Exec(context.Background(), `
		INSERT INTO requests (request_id, operator, consumer, endpoint_hash, method, path_template,
		                       unit_count, price_version, charged_amount, protocol, observed_ledger, period_id)
		VALUES ($1, $2, $3, $4, 'GET', '/v1/x', 1, 1, $5, 'x402', 1500, $6)`,
		shortID, testOperator, testConsumer, endpointHash, amount, periodID,
	)
	if err != nil {
		t.Fatalf("insert request with short request_id: %v", err)
	}

	_, err = a.fetchRequests(context.Background(), periodID)
	if err == nil {
		t.Fatal("fetchRequests returned nil error for a request_id shorter than 32 bytes, want error")
	}
	if !strings.Contains(err.Error(), "not 32 bytes") {
		t.Errorf("error = %v, want 'not 32 bytes' in message", err)
	}
}

// TestFetchRequests_ShortEndpointHash covers the same 32-byte check for
// endpoint_hash rather than request_id.
func TestFetchRequests_ShortEndpointHash(t *testing.T) {
	pool := testMeterPool(t)
	a := NewAnchorer(pool)

	var periodID int64
	err := pool.QueryRow(context.Background(), `
		INSERT INTO periods (operator, consumer, protocol, price_version, period_start, period_end, status, closed_at)
		VALUES ($1, $2, 'x402', 1, 2000, 2999, 'closed', now())
		RETURNING id`,
		testOperator, testConsumer,
	).Scan(&periodID)
	if err != nil {
		t.Fatalf("insert period: %v", err)
	}

	requestID := make([]byte, 32)
	shortHash := []byte{0xAB, 0xCD}
	amount := pgtype.Numeric{Int: big.NewInt(500), Exp: 0, Valid: true}

	_, err = pool.Exec(context.Background(), `
		INSERT INTO requests (request_id, operator, consumer, endpoint_hash, method, path_template,
		                       unit_count, price_version, charged_amount, protocol, observed_ledger, period_id)
		VALUES ($1, $2, $3, $4, 'GET', '/v1/y', 1, 1, $5, 'x402', 2500, $6)`,
		requestID, testOperator, testConsumer, shortHash, amount, periodID,
	)
	if err != nil {
		t.Fatalf("insert request with short endpoint_hash: %v", err)
	}

	_, err = a.fetchRequests(context.Background(), periodID)
	if err == nil {
		t.Fatal("fetchRequests returned nil error for an endpoint_hash shorter than 32 bytes, want error")
	}
	if !strings.Contains(err.Error(), "not 32 bytes") {
		t.Errorf("error = %v, want 'not 32 bytes' in message", err)
	}
}
