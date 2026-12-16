package weather

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// A fake archive answering one leap year: the 29th must go, the request must
// carry the rounded square and never the exact position, and the second ask
// must come from the cache.
func TestYearRoundsTheSquareDropsTheLeapDayAndCaches(t *testing.T) {
	asked := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		if q := r.URL.Query(); q.Get("latitude") != "56.7" || q.Get("longitude") != "-3.7" {
			t.Errorf("sent %s,%s; want the 0.1° square 56.7,-3.7", q.Get("latitude"), q.Get("longitude"))
		}
		var ts, v []string
		for at := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC); at.Year() == 2024; at = at.Add(time.Hour) {
			ts, v = append(ts, fmt.Sprint(at.Unix())), append(v, "5")
		}
		_, _ = fmt.Fprintf(w, `{"hourly":{"time":[%s],"temperature_2m":[%s],"shortwave_radiation":[%s]}}`,
			strings.Join(ts, ","), strings.Join(v, ","), strings.Join(v, ","))
	}))
	defer srv.Close()
	a := Archive{BaseURL: srv.URL, Dir: t.TempDir()}
	for i := 0; i < 2; i++ {
		hs, err := a.Year(context.Background(), 56.7234, -3.7189, 2024)
		if err != nil {
			t.Fatal(err)
		}
		if len(hs) != 8760 {
			t.Fatalf("%d hours, want 8760", len(hs))
		}
	}
	if asked != 1 {
		t.Fatalf("archive asked %d times, want once and then the cache", asked)
	}
}
