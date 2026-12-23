package stellar

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stellar/go-stellar-sdk/xdr"
)

func TestGetDispute_And_ScvOptionalAddress_Branches(t *testing.T) {
	t.Run("GetDispute simulation error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "rpc down", http.StatusInternalServerError)
		}))
		t.Cleanup(srv.Close)
		reg := NewStatementRegistry(NewClient(srv.URL, nil), "CB2IEP4SQ2GC5747HFHNMXEYWEULC5Z5TTTLET2QA4CAA5SYCWAXFKAW", "")
		_, err := reg.GetDispute(context.Background(), registryOperator, 3)
		if err == nil {
			t.Fatal("GetDispute returned nil error, want error")
		}
	})

	t.Run("GetDispute wrong result type", func(t *testing.T) {
		xdrVal, err := MarshalScValBase64(ScvU32(99))
		if err != nil {
			t.Fatalf("build xdr: %v", err)
		}
		srv := simulateResultServer(t, xdrVal)
		reg := NewStatementRegistry(NewClient(srv.URL, nil), "CB2IEP4SQ2GC5747HFHNMXEYWEULC5Z5TTTLET2QA4CAA5SYCWAXFKAW", "")
		_, err = reg.GetDispute(context.Background(), registryOperator, 3)
		if err == nil {
			t.Fatal("GetDispute returned nil error, want error")
		}
	})

	t.Run("scvOptionalAddress unsupported type", func(t *testing.T) {
		opt := &xdr.ScVec{}
		val := xdr.ScVal{
			Type: xdr.ScValTypeScvVec,
			Vec:  &opt,
		}
		encoded, err := xdr.MarshalBase64(val)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		srv := simulateResultServer(t, encoded)
		reg := NewStatementRegistry(NewClient(srv.URL, nil), "CB2IEP4SQ2GC5747HFHNMXEYWEULC5Z5TTTLET2QA4CAA5SYCWAXFKAW", "")
		_, err = reg.GetDispute(context.Background(), registryOperator, 3)
		if err == nil {
			t.Fatal("GetDispute returned nil error for bad optional address vec")
		}
	})
}
