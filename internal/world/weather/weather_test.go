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
		_, _ = fmt.Fprintf(w, `{"hourly":{"time":[%s],"temperature_2m":[%s],"shortwave_radiation":[%s],"diffuse_radiation":[%s]}}`,
			strings.Join(ts, ","), strings.Join(v, ","), strings.Join(v, ","), strings.Join(v, ","))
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

// The archive's radiation stamped 10:00 is the mean of 09:00 to 10:00, so it
// belongs to the hour that starts at 09:00.
func TestMeasuredLightBelongsToTheHourBeforeItsStamp(t *testing.T) {
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	var b strings.Builder
	b.WriteString(`{"hourly":{"time":[`)
	for i := 0; i < 8760; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprint(&b, start.Add(time.Duration(i)*time.Hour).Unix())
	}
	b.WriteString(`],"temperature_2m":[`)
	for i := 0; i < 8760; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString("5")
	}
	b.WriteString(`],"shortwave_radiation":[`)
	for i := 0; i < 8760; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		if i == 10 {
			b.WriteString("300")
		} else {
			b.WriteString("0")
		}
	}
	b.WriteString(`],"diffuse_radiation":[0`)
	for i := 1; i < 8760; i++ {
		if i == 10 {
			b.WriteString(",120")
		} else {
			b.WriteString(",0")
		}
	}
	b.WriteString(`]}}`)
	hs, err := decode(strings.NewReader(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	if hs[9].GHIWM2 != 300 || hs[9].DiffuseWM2 != 120 || hs[10].GHIWM2 != 0 {
		t.Errorf("09:00 hour %v W/m², 10:00 hour %v; want the light in the 09:00 hour", hs[9].GHIWM2, hs[10].GHIWM2)
	}
}

// In a leap year the dropped 29 February moves every later day one earlier.
func TestAnHoursPlaceSkipsTheLeapDay(t *testing.T) {
	for _, c := range []struct {
		at   time.Time
		want int
	}{
		{time.Date(2025, 12, 21, 10, 0, 0, 0, time.UTC), (355-1)*24 + 10},
		{time.Date(2024, 12, 21, 10, 0, 0, 0, time.UTC), (355-1)*24 + 10},
		{time.Date(2024, 2, 28, 3, 0, 0, 0, time.UTC), (59-1)*24 + 3},
		{time.Date(2024, 2, 29, 3, 0, 0, 0, time.UTC), (59-1)*24 + 3},
		{time.Date(2024, 12, 31, 23, 0, 0, 0, time.UTC), 8759},
	} {
		if got := HourIndex(c.at); got != c.want {
			t.Errorf("%s: %d, want %d", c.at.Format(time.DateTime), got, c.want)
		}
	}
}
