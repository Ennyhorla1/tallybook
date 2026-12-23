package stellar

import (
	"context"
	"errors"
	"testing"
	"github.com/stellar/go-stellar-sdk/xdr"
)

func TestChannel_ReadAddress_Branches(t *testing.T) {
	tests := []struct {
		name       string
		setup      func(*testing.T) *Channel
		wantPrefix string
		check      func(*testing.T, error)
	}{
		{
			name: "simulation error",
			setup: func(t *testing.T) *Channel {
				srv := singleFixtureServer(t, "simulate_transaction_error")
				return NewChannel(NewClient(srv.URL, nil), "CB2IEP4SQ2GC5747HFHNMXEYWEULC5Z5TTTLET2QA4CAA5SYCWAXFKAW", "")
			},
			wantPrefix: "channel: ",
			check: func(t *testing.T, err error) {
				var simErr *ErrSimulationFailed
				if !errors.As(err, &simErr) {
					t.Errorf("error = %v, want *ErrSimulationFailed", err)
				}
			},
		},
		{
			name: "wrong result ScVal type",
			setup: func(t *testing.T) *Channel {
				xdrVal, err := MarshalScValBase64(ScvU32(42))
				if err != nil {
					t.Fatalf("build wrong-type result: %v", err)
				}
				srv := simulateResultServer(t, xdrVal)
				return NewChannel(NewClient(srv.URL, nil), "CB2IEP4SQ2GC5747HFHNMXEYWEULC5Z5TTTLET2QA4CAA5SYCWAXFKAW", "")
			},
			wantPrefix: "channel: ",
			check: func(t *testing.T, err error) {
				var wrongType *ErrWrongScValType
				if !errors.As(err, &wrongType) {
					t.Errorf("error = %v, want *ErrWrongScValType", err)
				}
			},
		},
		{
			name: "invalid address string in ScVal",
			setup: func(t *testing.T) *Channel {
				var addr xdr.ScAddress
				addr.Type = xdr.ScAddressTypeScAddressTypeAccount
				// invalid account ID bytes
				val := xdr.ScVal{
					Type:    xdr.ScValTypeScvAddress,
					Address: &addr,
				}
				encoded, err := xdr.MarshalBase64(val)
				if err != nil {
					t.Fatalf("marshal base64: %v", err)
				}
				srv := simulateResultServer(t, encoded)
				return NewChannel(NewClient(srv.URL, nil), "CB2IEP4SQ2GC5747HFHNMXEYWEULC5Z5TTTLET2QA4CAA5SYCWAXFKAW", "")
			},
			wantPrefix: "channel: ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			channel := tt.setup(t)
			ctx := context.Background()
			_, err := channel.Token(ctx)
			if err == nil {
				t.Fatalf("Token returned nil error, want error")
			}
			if !stringContains(err.Error(), tt.wantPrefix) {
				t.Errorf("error = %q, want prefix %q", err, tt.wantPrefix)
			}
			if tt.check != nil {
				tt.check(t, err)
			}
		})
	}
}

func stringContains(s, substr string) bool {
	return len(s) >= len(substr) && (s[:len(substr)] == substr || stringContains(s[1:], substr))
}
