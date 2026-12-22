package energy

import (
	"fmt"
	"math"
)

// Site is everything about a node that decides whether it survives the winter.
type Site struct {
	Name       string
	LatDeg     float64
	LonDeg     float64
	Battery    Battery
	Panel      Panel // zero PeakW means no solar
	Load       Load
	Duty       Duty
	TxPowerDBm float64
	// DrawMA, above zero, is the board's average current as measured, and
	// replaces Load and Duty: a firmware that keeps its processor awake
	// costs that, whatever a typical board's figures say.
	DrawMA float64

	// Weather, per month, as the average sky and the mean temperature.
	// Twelve entries, for a site with no measured year: an average has no dark
	// fortnight in it, so it is kinder to a battery than a real winter.
	SkyByMonth   [12]Sky
	TempCByMonth [12]float64

	// Horizon, if set, is the terrain's elevation angle at an azimuth, in
	// degrees. A panel behind a hill loses hours of morning sun, and that is
	// exactly the site error this exists to catch. When the sun is above 0
	// but below the horizon, only diffuse skylight reaches the panel.
	Horizon func(azimuthDeg float64) float64
	// Hours, when it holds a whole year (8760 of them, from 1 January 00:00
	// UTC), is measured weather and replaces the sky and temperature
	// tables: a real December, dark weeks and bright ones, rather than its
	// average.
	Hours []Hour
}

// Hour is one hour of measured weather: the mean light on flat ground over the
// hour, how much of that was diffuse, and the temperature.
type Hour struct {
	GHIWM2     float64
	DiffuseWM2 float64
	TempC      float64
}

// avgMA is the node's average current: as measured where it was, otherwise
// from the load at its duty cycle.
func (s Site) avgMA() float64 {
	if s.DrawMA > 0 {
		return s.DrawMA
	}
	return s.Load.AverageMA(s.Duty, s.TxPowerDBm)
}

// measured reports whether a site carries a whole year of weather.
func (s Site) measured() bool { return len(s.Hours) >= 8760 }

// dayTempC is the day's temperature: the mean of its measured hours when
// there are some, or the month's figure.
func (s Site) dayTempC(day int) float64 {
	if !s.measured() {
		return s.TempCByMonth[monthOf(day)]
	}
	sum := 0.0
	for h := 0; h < 24; h++ {
		sum += s.Hours[(day-1)*24+h].TempC
	}
	return sum / 24
}

// harvestW is the panel's output for one hour of one day, and what it would
// have been with no hill in the way.
func (s Site) harvestW(sun Sun, day, hour int, sky Sky) (got, open float64) {
	behind := s.Horizon != nil && sun.ElevationDeg > 0 && sun.ElevationDeg < s.Horizon(sun.AzimuthDeg)
	if s.measured() {
		h := s.Hours[(day-1)*24+hour]
		open = s.Panel.fromHour(sun, h, false)
		if behind {
			// Behind the hill only the sky's share arrives.
			return s.Panel.fromHour(sun, h, true), open
		}
		return open, open
	}
	open = s.Panel.HarvestW(sun, sky)
	if behind {
		// Behind the hill: the direct beam is gone, the sky is not.
		return s.Panel.fromSky(sun, sky, true), open
	}
	return open, open
}

// Day is one day of the simulated year.
type Day struct {
	DayOfYear   int
	HarvestWh   float64
	ConsumedWh  float64
	EndSoC      float64
	MinSoC      float64
	Dead        bool
	SunHoursEq  float64 // full-sun-equivalent hours, the number panel sizing uses
	MeanCurrmMA float64
}

// YearResult is a whole year at this site.
type YearResult struct {
	Days []Day

	// WorstSoC and WorstDay are the low point, which for a UK solar node is
	// almost always late December — and is the only number that decides whether
	// the site works.
	WorstSoC float64
	WorstDay int

	// DeadDays counts days on which the node stopped. Non-zero means the site
	// does not work, regardless of how good the annual average looks.
	DeadDays int

	// AutonomyDays is how long it lasts from full with no sun at all, at the
	// darkest month's temperature. The number to quote when someone asks "what
	// if it snows over".
	AutonomyDays float64
}

// SimulateYear runs a site through a year at hourly resolution.
//
// Hourly rather than daily because the thing being tested is whether the pack
// gets through the night, and a daily energy balance cannot see a night.
//
// The year reported is the second of two. The first starts from a full pack
// on 1 January, which is not the cautious start it looks like: a site that
// runs down through the autumn reaches December well short of full, and the
// January after it starts there, not at 100%. Reported from a full pack, the
// darkest weeks of the year read as its best, and a site that dies every
// January was called sound. The second year starts where the first ended,
// which is the year the site actually lives.
func SimulateYear(s Site) (YearResult, error) {
	first, err := s.year(1)
	if err != nil {
		return YearResult{}, err
	}
	return s.year(first.Days[len(first.Days)-1].EndSoC)
}

// year is one pass of SimulateYear, from a state of charge on 1 January.
func (s Site) year(start float64) (YearResult, error) {
	if s.Battery.CapacityMAh <= 0 {
		return YearResult{}, fmt.Errorf("energy: %s: battery capacity is %.0f mAh", s.Name, s.Battery.CapacityMAh)
	}
	if s.Battery.Cells < 1 {
		return YearResult{}, fmt.Errorf("energy: %s: battery has %d cells", s.Name, s.Battery.Cells)
	}

	res := YearResult{WorstSoC: 1}
	soc := start

	for day := 1; day <= 365; day++ {
		month := monthOf(day)
		sky := s.SkyByMonth[month]
		tempC := s.dayTempC(day)

		avgMA := s.avgMA()
		capacityMAh := s.Battery.CapacityAt(tempC, avgMA)
		packV := s.Battery.VoltageAt(soc)
		capacityWh := capacityMAh / 1000 * s.Battery.VoltageAt(0.5)

		d := Day{DayOfYear: day, MinSoC: soc, MeanCurrmMA: avgMA}

		for hour := 0.0; hour < 24; hour++ {
			sun := SunAt(s.LatDeg, s.LonDeg, day, hour+0.5)
			harvestW, openW := s.harvestW(sun, day, int(hour), sky)
			drawW := avgMA / 1000 * packV

			d.HarvestWh += harvestW
			d.ConsumedWh += drawW
			if sun.ElevationDeg > 0 {
				d.SunHoursEq += openW / math.Max(s.Panel.PeakW, 1e-9)
			}

			if capacityWh > 0 {
				soc = clamp(soc+(harvestW-drawW)/capacityWh, 0, 1)
			}
			packV = s.Battery.VoltageAt(soc)
			if soc < d.MinSoC {
				d.MinSoC = soc
			}
			if s.Battery.Dead(soc) {
				d.Dead = true
			}
		}

		d.EndSoC = soc
		if d.Dead {
			res.DeadDays++
		}
		if d.MinSoC < res.WorstSoC {
			res.WorstSoC, res.WorstDay = d.MinSoC, day
		}
		res.Days = append(res.Days, d)
	}

	res.AutonomyDays = autonomy(s)
	return res, nil
}

// coldestMonthC is the mean temperature of the site's coldest month.
func (s Site) coldestMonthC() float64 {
	var sum, days [12]float64
	for day := 1; day <= 365; day++ {
		m := monthOf(day)
		sum[m] += s.dayTempC(day)
		days[m]++
	}
	coldest := math.Inf(1)
	for m := range sum {
		coldest = min(coldest, sum[m]/days[m])
	}
	return coldest
}

// autonomy is days from full with no harvest, at the coldest month.
func autonomy(s Site) float64 {
	coldestC := s.coldestMonthC()
	avgMA := s.avgMA()
	if avgMA <= 0 {
		return math.Inf(1)
	}
	capacityMAh := s.Battery.CapacityAt(coldestC, avgMA)

	// Usable capacity stops at the cutoff voltage, not at zero charge. A pack
	// whose regulator drops out at 60% state of charge has 60% less autonomy
	// than its capacity suggests, and that is a real and common outcome.
	usable := 1.0
	for soc := 0.0; soc <= 1.0; soc += 0.01 {
		if !s.Battery.Dead(soc) {
			usable = 1 - soc
			break
		}
	}
	return capacityMAh * usable / avgMA / 24
}

// monthOf is the zero-based month containing a day of the year. Non-leap.
func monthOf(dayOfYear int) int {
	cum := [...]int{31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334, 365}
	for m, end := range cum {
		if dayOfYear <= end {
			return m
		}
	}
	return 11
}
