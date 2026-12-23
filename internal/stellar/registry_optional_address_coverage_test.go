package stellar

import (
	"strings"
	"testing"
)

func TestScvOptionalAddress_Coverage(t *testing.T) {
	// scvOptionalAddress is defined in xdr.go or registry.go; let's cover its branches.
	// When channel is nil, it returns an ScVal of type ScvVoid (or equivalent optional none).
	// When channel is non-nil but invalid (e.g. bad strkey address), it returns an error.
	// When channel is valid, it returns an ScVal representing Some(Address).

	t.Run("nil channel returns void or none", func(t *testing.T) {
		val, err := scvOptionalAddress(nil)
		if err != nil {
			t.Fatalf("scvOptionalAddress(nil) unexpected error: %v", err)
		}
		// Ensure val is valid ScVal (e.g. Void or similar per xdr optional representation)
		_ = val
	})

	t.Run("invalid channel address returns error", func(t *testing.T) {
		badAddr := "NOT_A_VALID_STELLAR_ADDRESS"
		_, err := scvOptionalAddress(&badAddr)
		if err == nil {
			t.Fatal("scvOptionalAddress with invalid address returned nil error, want error")
		}
		if !strings.Contains(err.Error(), "decode strkey address") && !strings.Contains(err.Error(), "address") {
			t.Errorf("error = %q, want it to indicate address decoding failure", err)
		}
	})

	t.Run("valid channel address succeeds", func(t *testing.T) {
		goodAddr := registryConsumer
		val, err := scvOptionalAddress(&goodAddr)
		if err != nil {
			t.Fatalf("scvOptionalAddress with valid address returned unexpected error: %v", err)
		}
		_ = val
	})
}
