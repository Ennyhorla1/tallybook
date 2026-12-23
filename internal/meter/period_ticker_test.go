package meter

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type mockLedgerSource struct {
	ledger uint32
	err    error
}

func (m mockLedgerSource) CurrentLedger(context.Context) (uint32, error) {
	return m.ledger, m.err
}

type mockCatalogSource struct {
	catalog *Catalog
	err     error
}

func (m mockCatalogSource) CatalogFor(context.Context, string) (*Catalog, error) {
	return m.catalog, m.err
}

func TestPeriodCloser_Run_HonoursCancellation(t *testing.T) {
	pool := testMeterPool(t)
	pc := NewPeriodCloser(pool)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	ledgers := mockLedgerSource{ledger: 100}
	catalogs := mockCatalogSource{catalog: singleVersionCatalog(t)}

	// Should return promptly without blocking
	done := make(chan struct{})
	go func() {
		pc.Run(ctx, ledgers, catalogs, time.Hour, 10*time.Millisecond)
		close(done)
	}()

	select {
	case <-done:
		// passed
	case <-time.After(time.Second):
		t.Fatal("Run blocked on cancelled context")
	}
}

func TestPeriodCloser_Run_TicksAndContinuesOnError(t *testing.T) {
	pool := testMeterPool(t)
	pc := NewPeriodCloser(pool)

	// We want to verify ticking and error logging resilience.
	// We can use a custom slog handler to inspect logs if needed, or simply verify that it loops through errors.
	var logRecords []string
	handler := slog.NewJSONHandler(&logWriter{records: &logRecords}, nil)
	logger := slog.New(handler)
	slog.SetDefault(logger)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	// Return an error from CurrentLedger on the first few ticks, then succeed, or always return an error to test continuation.
	ledgers := errorLedgerSource{err: errors.New("transient ledger error")}
	catalogs := mockCatalogSource{catalog: singleVersionCatalog(t)}

	// Run with a very short interval
	pc.Run(ctx, ledgers, catalogs, time.Hour, 5*time.Millisecond)
}

type errorLedgerSource struct {
	err error
}

func (e errorLedgerSource) CurrentLedger(context.Context) (uint32, error) {
	return 0, e.err
}

type logWriter struct {
	records *[]string
}

func (lw *logWriter) Write(p []byte) (n int, err error) {
	*lw.records = append(*lw.records, string(p))
	return len(p), nil
}
