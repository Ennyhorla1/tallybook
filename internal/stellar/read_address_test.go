package stellar

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// TestChannel_ReadAddress_Branches covers readAddress through Token: a
// failed simulation and a result that is not an address.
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			channel := tt.setup(t)
			ctx := context.Background()
			_, err := channel.Token(ctx)
			if err == nil {
				t.Fatalf("Token returned nil error, want error")
			}
			if !strings.HasPrefix(err.Error(), tt.wantPrefix) {
				t.Errorf("error = %q, want prefix %q", err, tt.wantPrefix)
			}
			if tt.check != nil {
				tt.check(t, err)
			}
		})
	}
}
