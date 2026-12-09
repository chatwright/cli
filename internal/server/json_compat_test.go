package server

import (
	"bytes"
	jsonv1 "encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServerJSONLegacyCompatibility(t *testing.T) {
	t.Run("writeJSONNilSlicesAndHTML", func(t *testing.T) {
		rec := httptest.NewRecorder()
		payload := datastateQueryResponse{
			Verdict: "unsupported",
			Rows:    nil,
			Detail:  "<unsupported>&details",
		}
		writeJSON(rec, http.StatusOK, payload)

		var want bytes.Buffer
		if err := jsonv1.NewEncoder(&want).Encode(payload); err != nil {
			t.Fatalf("legacy encode: %v", err)
		}
		if !bytes.Equal(rec.Body.Bytes(), want.Bytes()) {
			t.Fatalf("writeJSON bytes changed:\ngot:  %s\nwant: %s", rec.Body.String(), want.String())
		}
	})

	t.Run("datastateFirstValueAndCaseInsensitive", func(t *testing.T) {
		srv, err := New(Config{})
		if err != nil {
			t.Fatal(err)
		}
		ts := httptest.NewServer(srv.Handler())
		defer ts.Close()

		resp, err := http.Post(ts.URL+"/datastate/query", "application/json", bytes.NewBufferString(`{"QUERY":"select 1"} {"trailing":true}`))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200 (legacy Decoder first-value + case-insensitive semantics)", resp.StatusCode)
		}
	})
}
