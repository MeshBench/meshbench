package provider_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/world/provider"
)

func TestCopiesListsWhatEachObserverHeard(t *testing.T) {
	const page = `{"packets":[{"hash":"h1","observations":[
	 {"direction":"rx","observer_id":"AA","observer_name":"One","resolved_path":["k1",null],"path_json":"[\"1111\",\"2222\"]","timestamp":"2026-12-30T11:00:00Z"},
	 {"direction":"rx","observer_id":"BB","observer_name":"Two","resolved_path":["k1","k2"],"path_json":"[\"11\",\"2222\"]","timestamp":"2026-12-30T11:00:01Z"},
	 {"direction":"tx","observer_id":"BB","observer_name":"Two","resolved_path":["k2"],"path_json":"[\"2222\"]","timestamp":"2026-12-30T11:00:02Z"},
	 {"direction":"rx","observer_id":"AA","observer_name":"One","resolved_path":["k1"],"path_json":"[\"1111\"]","timestamp":"2026-12-29T11:00:00Z"}]}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, page)
	}))
	defer srv.Close()
	since := time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)
	got, err := (&provider.CoreScope{BaseURL: srv.URL}).Copies(context.Background(), since, 1000)
	if err != nil {
		t.Fatal(err)
	}
	// Not what was sent, and not what is older than asked for.
	if len(got) != 2 {
		t.Fatalf("%d copies, want 2: %+v", len(got), got)
	}
	if r := got[0].Relays; len(r) != 2 || r[0] != "k1" || r[1] != "" {
		t.Errorf("an unresolved relay came out as %q", r)
	}
	// One byte names several nodes, so the name beside it is a guess.
	if r := got[1].Relays; r[0] != "" || r[1] != "k2" {
		t.Errorf("a one-byte hash was believed: %q", r)
	}
}
