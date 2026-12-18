package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/mesh/packet"
)

// One observer's day comes back as the copies it heard, in the order heard,
// each on the path it was heard by - not the transmission's first path, and
// not another observer's copies.
func TestHeardByIsOneObserversCopiesOnTheirOwnPaths(t *testing.T) {
	var asked string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/observers":
			_, _ = w.Write([]byte(`{"observers":[{"id":"Q","name":"Quiet","packet_count":3},{"id":"AB","name":"Aberdour","packet_count":900,"last_seen":"2026-12-17T01:00:00Z"}]}`))
		case "/api/packets":
			asked = r.URL.RawQuery
			// A flood message with one three-byte hop, heard by Aberdour twice
			// (late copy first in the list), once by someone else, once as its
			// own transmission, and once outside the day.
			_, _ = w.Write([]byte(`{"packets":[{"raw_hex":"0981AABBCC010203","observations":[
				{"observer_id":"ab","timestamp":"2026-12-16T00:00:09Z","path_json":"[\"1360F7\",\"D41EE2\"]"},
				{"observer_id":"AB","timestamp":"2026-12-16T00:00:04Z","path_json":["1360F7"]},
				{"observer_id":"ZZ","timestamp":"2026-12-16T00:00:05Z","path_json":"[]"},
				{"observer_id":"AB","direction":"tx","timestamp":"2026-12-16T00:00:06Z","path_json":"[]"},
				{"observer_id":"AB","timestamp":"2026-12-17T00:00:00Z","path_json":"[]"}]}]}`))
		}
	}))
	defer srv.Close()
	c := &CoreScope{BaseURL: srv.URL, HTTP: srv.Client()}
	obs, err := c.Observers(context.Background())
	if err != nil || len(obs) != 2 || obs[0].Name != "Aberdour" || obs[0].LastSeen.IsZero() {
		t.Fatalf("observers %+v %v", obs, err)
	}
	day := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	got, err := c.HeardBy(context.Background(), "AB", day, day.Add(24*time.Hour), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("%d frames, want Aberdour's two received copies inside the day", len(got))
	}
	if !got[0].At.Before(got[1].At) || got[0].At.Second() != 4 {
		t.Errorf("not in the order heard: %v then %v", got[0].At, got[1].At)
	}
	for i, hops := range []int{1, 2} {
		d := packet.Dissect(got[i].Raw)
		if d.HopCount() != hops || d.PathHashSize != 3 || len(d.Payload) != 3 {
			t.Errorf("copy %d read as %d hops of %d bytes, payload % X", i, d.HopCount(), d.PathHashSize, d.Payload)
		}
	}
	for _, want := range []string{"observer=AB", "excludeTx=true", "order=asc", "expand=observations", "since=2026-12-16T00%3A00%3A00Z"} {
		if !strings.Contains(asked, want) {
			t.Errorf("the query %q does not carry %s", asked, want)
		}
	}
}
