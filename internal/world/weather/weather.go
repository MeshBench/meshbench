// Package weather is a year of measured hourly sunlight and temperature for a
// place, from Open-Meteo's historical archive, kept on disk once fetched.
//
// Positions are rounded to a 0.1° square (about 7 by 11 km here) before any
// request leaves the machine, so a site's exact position is never sent, and
// sites near each other share one cached year. Only data crosses the network,
// and none of the simulation depends on it: a caller without it falls back to
// the energy model's stated monthly figures, and says so.
package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/MeshBench/meshbench/internal/diag/plain"
	"github.com/MeshBench/meshbench/internal/mesh/energy"
)

// Cell is a 0.1° square.
type Cell struct{ Lat, Lon float64 }

// CellFor rounds a position to its square.
func CellFor(lat, lon float64) Cell {
	return Cell{Lat: math.Round(lat*10) / 10, Lon: math.Round(lon*10) / 10}
}

func (c Cell) key() string { return fmt.Sprintf("%.1f_%.1f", c.Lat, c.Lon) }

// Archive fetches and caches years of weather.
type Archive struct {
	// BaseURL is Open-Meteo's archive host; empty means the public one.
	BaseURL string
	// Dir is the cache directory; empty means the user cache.
	Dir  string
	HTTP *http.Client
}

// Year returns the 8760 hours of a calendar year at a position, from 1
// January 00:00 UTC, from the cache or the archive. A leap year's 29 February
// is dropped so every year lines up with the energy model's 365 days.
func (a Archive) Year(ctx context.Context, lat, lon float64, year int) ([]energy.Hour, error) {
	cell := CellFor(lat, lon)
	path, err := a.path(cell, year)
	if err != nil {
		return nil, err
	}
	if b, err := os.ReadFile(path); err == nil {
		var hs []energy.Hour
		if json.Unmarshal(b, &hs) == nil && len(hs) == 8760 {
			return hs, nil
		}
	}
	hs, err := a.fetch(ctx, cell, year)
	if err != nil {
		return nil, err
	}
	if b, err := json.Marshal(hs); err == nil {
		_ = os.MkdirAll(filepath.Dir(path), 0o755)
		_ = os.WriteFile(path, b, 0o644)
		for _, old := range a.oldPaths(cell, year) {
			_ = os.Remove(old)
		}
	}
	return hs, nil
}

// LatestFullYear is the most recent calendar year the archive holds whole:
// it runs about a week behind today.
func LatestFullYear(now time.Time) int { return now.Add(-8*24*time.Hour).Year() - 1 }

func (a Archive) path(c Cell, year int) (string, error) {
	dir := a.Dir
	if dir == "" {
		d, err := os.UserCacheDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(d, "meshbench", "weather")
	}
	return filepath.Join(dir, c.key(), fmt.Sprintf("%d-%s.json", year, cacheForm)), nil
}

// cacheForm names the decoded form a cached year was written in. A cache
// holds decoded hours, so a change to decoding is a new name: years kept
// before the diffuse share was asked for read as having no sky at all.
const cacheForm = "sun-and-sky"

// oldPaths are where a year was cached before cacheForm, removed once the year
// is fetched again so the stale copies do not sit in the cache for ever.
func (a Archive) oldPaths(c Cell, year int) []string {
	p, err := a.path(c, year)
	if err != nil {
		return nil
	}
	dir := filepath.Dir(p)
	return []string{
		filepath.Join(dir, fmt.Sprintf("%d.json", year)),
		filepath.Join(dir, fmt.Sprintf("%d-hour-start.json", year)),
	}
}

func (a Archive) fetch(ctx context.Context, c Cell, year int) ([]energy.Hour, error) {
	base := a.BaseURL
	if base == "" {
		base = "https://archive-api.open-meteo.com"
	}
	q := url.Values{}
	q.Set("latitude", fmt.Sprintf("%.1f", c.Lat))
	q.Set("longitude", fmt.Sprintf("%.1f", c.Lon))
	q.Set("hourly", "temperature_2m,shortwave_radiation,diffuse_radiation")
	q.Set("start_date", fmt.Sprintf("%d-01-01", year))
	q.Set("end_date", fmt.Sprintf("%d-12-31", year))
	q.Set("timezone", "GMT")
	q.Set("timeformat", "unixtime")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/archive?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "MeshBench (solar site study)")
	hc := a.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("weather archive: %w", err)
	}
	defer resp.Body.Close()
	if err := plain.Refused(resp); err != nil {
		return nil, err
	}
	return decode(io.LimitReader(resp.Body, 16<<20))
}

// HourIndex is where the hour starting at t sits in a decoded year: 29
// February is dropped to keep every year 8760 hours, so in a leap year every
// day after it sits one earlier than its YearDay says, and 29 February itself
// reads 28 February's hours.
func HourIndex(t time.Time) int {
	day := t.YearDay()
	leap := time.Date(t.Year(), time.December, 31, 0, 0, 0, 0, time.UTC).YearDay() == 366
	if leap && day >= 60 {
		day--
	}
	return (min(day, 365)-1)*24 + t.Hour()
}

// decode reads the archive's answer into 365 days of hours. A missing hour
// takes the one before it: the archive leaves the odd gap, and a hole would
// shift every later hour onto the wrong time of day.
func decode(r io.Reader) ([]energy.Hour, error) {
	var raw struct {
		Hourly struct {
			Time []int64    `json:"time"`
			Temp []*float64 `json:"temperature_2m"`
			Sun  []*float64 `json:"shortwave_radiation"`
			Sky  []*float64 `json:"diffuse_radiation"`
		} `json:"hourly"`
	}
	if err := json.NewDecoder(r).Decode(&raw); err != nil {
		return nil, fmt.Errorf("weather archive: decoding: %w", err)
	}
	h := raw.Hourly
	if len(h.Temp) != len(h.Time) || len(h.Sun) != len(h.Time) || len(h.Sky) != len(h.Time) {
		return nil, errors.New("weather archive: hourly series differ in length")
	}
	out := make([]energy.Hour, 0, 8760)
	var last energy.Hour
	for i, t := range h.Time {
		at := time.Unix(t, 0).UTC()
		if at.Month() == time.February && at.Day() == 29 {
			continue
		}
		cur := last
		if h.Temp[i] != nil {
			cur.TempC = *h.Temp[i]
		}
		// The archive's radiation is the mean of the hour before its stamp:
		// the 10:00 figure is 09:00 to 10:00. Hour i here is i to i+1, so it
		// takes the next stamp's. Read as its own stamp's, measured light
		// came an hour early and met the wrong sun angle.
		if i+1 >= len(h.Sun) {
			cur.GHIWM2, cur.DiffuseWM2 = 0, 0 // the last hour of the year is night
		} else {
			if h.Sun[i+1] != nil {
				cur.GHIWM2 = *h.Sun[i+1]
			}
			if h.Sky[i+1] != nil {
				cur.DiffuseWM2 = *h.Sky[i+1]
			}
		}
		out, last = append(out, cur), cur
	}
	if len(out) != 8760 {
		return nil, fmt.Errorf("weather archive: %d hours, want 8760", len(out))
	}
	return out, nil
}
