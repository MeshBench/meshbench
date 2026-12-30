package session

import (
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/provider"
)

// A site that lists no regions answers with its own page, and the names
// somebody types are what is left to go by.
func TestRegionsAreNamedWhereTheSiteListsNone(t *testing.T) {
	payload := []byte{0x11, 1, 2, 3, 4, 5, 6, 7}
	key := provider.RegionKey("#it")
	mac := hmac.New(sha256.New, key[:])
	mac.Write(append([]byte{5}, payload...))
	code := mac.Sum(nil)
	raw := append([]byte{0x14, code[0], code[1], 0, 0, 1, 0xab}, payload...)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/packets" {
			_, _ = io.WriteString(w, "<!DOCTYPE html>")
			return
		}
		_, _ = fmt.Fprintf(w, `{"packets":[{"raw_hex":"%x","hash":"h","observer_name":"o","resolved_path":["ab01"],"timestamp":%q}]}`,
			raw, time.Now().UTC().Format(time.RFC3339))
	}))
	defer srv.Close()
	for typed, want := range map[string]int{"": 1, "lom, it": 0} {
		st := state.New(10)
		s := &Sim{imp: &importState{url: srv.URL}}
		registerImport(st, s)
		st.HandleInternal("test.look", func(w *state.World, _ any) (any, error) {
			w.Import = &state.Import{URL: srv.URL}
			return nil, nil
		})
		go st.Run(t.Context())
		if _, err := st.Do(t.Context(), "test.look", nil); err != nil {
			t.Fatal(err)
		}
		if _, err := st.Do(t.Context(), "infer.run", map[string]any{"regions": typed}); err != nil {
			t.Fatal(err)
		}
		done := func() bool {
			for _, j := range st.Snapshot().Jobs {
				if j.ID == "infer" {
					return j.Finished
				}
			}
			return false
		}
		for deadline := time.Now().Add(10 * time.Second); !done() && time.Now().Before(deadline); {
			time.Sleep(5 * time.Millisecond)
		}
		if got := st.Snapshot().Import.UnnamedRegions; got != want {
			t.Errorf("with %q typed, %d messages had no name, want %d", typed, got, want)
		}
		if relay := s.imp.inferred["ab01"]; relay == nil || len(relay.Regions) != 1-want {
			t.Errorf("with %q typed, the relay came out as %+v", typed, relay)
		}
	}
}
