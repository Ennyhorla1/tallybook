package stellar_test

import (
	"context"
	"time"

	"github.com/Tallybook-Org/tallybook/internal/stellar"
)

// ExampleStatementRegistry_VerifyUsage demonstrates calling StatementRegistry.VerifyUsage
// with a timeout context. No Output: comment is asserted because this example runs against
// stubbed/uninitialized instances where no live Soroban RPC or database is active.
func ExampleStatementRegistry_VerifyUsage() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var registry *stellar.StatementRegistry
	var leaf [32]byte
	var proof [][32]byte

	_, _ = registry.VerifyUsage(ctx, "operator-address", 1, leaf, proof)
}
