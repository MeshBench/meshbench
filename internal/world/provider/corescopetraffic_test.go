package provider_test

import (
	"context"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/mesh/packet"
	"github.com/MeshBench/meshbench/internal/world/provider"
)

func trafficFrom(t *testing.T, packets string, ours ...string) []provider.CarriedFrame {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"total":1,"packets":[`+packets+`]}`)
	}))
	defer srv.Close()
	keys := map[string]bool{}
	for _, k := range ours {
		keys[k] = true
	}
	day := time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)
	got, err := (&provider.CoreScope{BaseURL: srv.URL}).Traffic(context.Background(), day, day.Add(24*time.Hour), keys, nil)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func pathOf(t *testing.T, raw []byte) string {
	t.Helper()
	d := packet.Dissect(raw)
	if d.Truncated {
		t.Fatalf("a frame nobody can read: %x", raw)
	}
	return hex.EncodeToString(d.PathHashes)
}

// A flood reaches us at the first of our repeaters on the path, carrying the
// hops it had when it got there.
func TestAFloodIsGivenToTheFirstOfOursThatCarriedIt(t *testing.T) {
	got := trafficFrom(t, `{"hash":"h","raw_hex":"15400102030405","observations":[
	 {"direction":"rx","timestamp":"2026-12-30T10:00:05Z","path_json":"[\"1111\",\"2222\",\"3333\"]","resolved_path":["out","AA","bb"]},
	 {"direction":"rx","timestamp":"2026-12-30T10:00:04Z","path_json":"[\"1111\",\"4444\"]","resolved_path":["out","other"]}]}`, "aa", "bb")
	if len(got) != 1 || got[0].By != "aa" || got[0].Sent {
		t.Fatalf("got %+v", got)
	}
	if p := pathOf(t, got[0].Raw); p != "1111" {
		t.Errorf("it arrives with the path %s, want the one hop before us", p)
	}
}

// A directed packet is sent on by each repeater of its route, less the hops
// already made.
func TestADirectedPacketIsSentByEachOfOursOnItsRoute(t *testing.T) {
	got := trafficFrom(t, `{"hash":"h","raw_hex":"0a400102030405","observations":[
	 {"direction":"rx","timestamp":"2026-12-30T10:00:05Z","path_json":"[\"2222\",\"3333\"]","resolved_path":["bb","cc"]},
	 {"direction":"rx","timestamp":"2026-12-30T10:00:03Z","path_json":"[\"1111\",\"2222\",\"3333\"]","resolved_path":["aa","bb","cc"]}]}`, "aa", "cc")
	if len(got) != 2 || got[0].By != "aa" || got[1].By != "cc" || !got[0].Sent || !got[0].At.Before(got[1].At) {
		t.Fatalf("got %+v", got)
	}
	if a, c := pathOf(t, got[0].Raw), pathOf(t, got[1].Raw); a != "22223333" || c != "" {
		t.Errorf("sent on with the paths %q and %q", a, c)
	}
}

// Our nodes send their own adverts here, so the real ones would be a second.
func TestOurOwnAdvertsAreLeftOut(t *testing.T) {
	key := "abababababababababababababababababababababababababababababababab"
	row := `{"hash":"h","raw_hex":"1140` + key + `0000","observations":[
	 {"direction":"rx","timestamp":"2026-12-30T10:00:05Z","path_json":"[\"1111\"]","resolved_path":["aa"]}]}`
	if got := trafficFrom(t, row, "aa", key); len(got) != 0 {
		t.Errorf("our own advert came back: %+v", got)
	}
	if got := trafficFrom(t, row, "aa"); len(got) != 1 {
		t.Errorf("somebody else's was left out: %+v", got)
	}
}
