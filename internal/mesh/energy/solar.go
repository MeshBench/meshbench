package energy

import "math"

// Panel is a photovoltaic panel as mounted, not as sold.
type Panel struct {
	// PeakW at 1000 W/m² and 25 °C — the number on the label.
	PeakW float64

	// TiltDeg from horizontal and AzimuthDeg as a compass bearing. A panel
	// bolted flat to the top of a pole is Tilt 0, and in Scotland that is a
	// materially worse panel than the same one at 50°.
	TiltDeg    float64
	AzimuthDeg float64

	// SoilingFactor in [0,1] for dirt, bird mess and winter grime. 0.9 is a
	// panel someone visits; 0.7 is one on a hill that nobody has touched.
	SoilingFactor float64

	// ChargeEfficiency of the controller. A PWM controller on a 12 V panel
	// charging a Li-ion pack throws away a lot; MPPT rather less. 0.75 PWM,
	// 0.95 MPPT.
	ChargeEfficiency float64
}

// Sun is where the sun is, and how much of it gets through.
type Sun struct {
	// ElevationDeg above the horizon. Negative means night.
	ElevationDeg float64
	// AzimuthDeg is its compass bearing.
	AzimuthDeg float64
	// DirectNormalWM2 is clear-sky direct irradiance on a surface facing it.
	DirectNormalWM2 float64
	// DiffuseWM2 is skylight, which is what a panel lives on under overcast —
	// and in a British winter that is most of the resource, so leaving it out
	// would make every panel look useless.
	DiffuseWM2 float64
}

// SunAt computes the sun's position and clear-sky irradiance.
//
// latDeg north-positive, dayOfYear 1..365, hourUTC in decimal hours, lonDeg
// east-positive. The solar-position maths is the standard NOAA approximation,
// which is good to a fraction of a degree — far better than the cloud model it
// feeds, so it is not the limiting error.
func SunAt(latDeg, lonDeg float64, dayOfYear int, hourUTC float64) Sun {
	rad := math.Pi / 180

	// Declination, and the equation of time in minutes.
	g := 2 * math.Pi / 365 * (float64(dayOfYear) - 1 + (hourUTC-12)/24)
	decl := 0.006918 - 0.399912*math.Cos(g) + 0.070257*math.Sin(g) -
		0.006758*math.Cos(2*g) + 0.000907*math.Sin(2*g) -
		0.002697*math.Cos(3*g) + 0.00148*math.Sin(3*g)
	eqTime := 229.18 * (0.000075 + 0.001868*math.Cos(g) - 0.032077*math.Sin(g) -
		0.014615*math.Cos(2*g) - 0.040849*math.Sin(2*g))

	trueSolarTime := hourUTC*60 + eqTime + 4*lonDeg
	hourAngle := (trueSolarTime/4 - 180) * rad

	lat := latDeg * rad
	cosZenith := math.Sin(lat)*math.Sin(decl) + math.Cos(lat)*math.Cos(decl)*math.Cos(hourAngle)
	cosZenith = clamp(cosZenith, -1, 1)
	elevation := math.Asin(cosZenith) / rad

	az := math.Atan2(-math.Sin(hourAngle),
		math.Tan(decl)*math.Cos(lat)-math.Sin(lat)*math.Cos(hourAngle)) / rad
	if az < 0 {
		az += 360
	}

	s := Sun{ElevationDeg: elevation, AzimuthDeg: az}
	if elevation <= 0 {
		return s
	}

	// Kasten-Young air mass, which stays finite at the horizon where the naive
	// 1/cos(z) does not — and low sun is exactly the case that decides whether
	// a northern site survives December.
	zenith := 90 - elevation
	am := 1 / (cosZenith + 0.50572*math.Pow(96.07995-zenith, -1.6364))
	s.DirectNormalWM2 = 1353 * math.Pow(0.7, math.Pow(am, 0.678))
	// Simple diffuse fraction. Roughly 10% of the extraterrestrial normal on a
	// clear day, rising as the sun drops.
	s.DiffuseWM2 = 0.1 * 1353 * cosZenith
	return s
}

// Sky is a month's average light where there is no measured year: how much of
// a clear sky's light reached flat ground, and how much of what did was
// diffuse. Two recorded figures rather than a cloud cover, because the direct
// share cannot be worked out from the average of clear hours and dull ones: as
// one evenly hazy sky a flat panel beat a tilted one at 57 degrees north in
// December, and as a mix of the two a tilted one read half as much again as
// it gets.
type Sky struct{ Light, Diffuse float64 }

// HarvestW is the electrical power a panel delivers under a given sun and a
// month's average sky.
func (p Panel) HarvestW(s Sun, sky Sky) float64 { return p.fromSky(s, sky, false) }

// fromSky is HarvestW, or with skyOnly the diffuse light alone, for a panel
// the sun is behind a hill from.
func (p Panel) fromSky(s Sun, sky Sky, skyOnly bool) float64 {
	if p.PeakW <= 0 || s.ElevationDeg <= 0 {
		return 0
	}
	ghi := (s.DirectNormalWM2*math.Sin(s.ElevationDeg*math.Pi/180) + s.DiffuseWM2) * max(sky.Light, 0)
	diffuse := ghi * clamp(sky.Diffuse, 0, 1)
	if skyOnly {
		return p.onPlaneW(s, diffuse, diffuse)
	}
	return p.onPlaneW(s, ghi, diffuse)
}

// HarvestFromHour is the power a panel delivers under an hour of measured
// light.
//
// Measured light replaces the averages entirely, which is the
// point: a month's average cannot tell a bright December week from a dark
// one, and a battery only notices the dark one. The archive says how much of
// it was diffuse, and that is used as it stands: worked out from the total
// instead, a panel tilted south read a third low in December.
func (p Panel) HarvestFromHour(s Sun, h Hour) float64 {
	return p.fromHour(s, h, false)
}

// fromHour is HarvestFromHour, or with skyOnly the diffuse light alone, for a
// panel the sun is behind a hill from.
func (p Panel) fromHour(s Sun, h Hour, skyOnly bool) float64 {
	if p.PeakW <= 0 || s.ElevationDeg <= 0 || h.GHIWM2 <= 0 {
		return 0
	}
	diffuse := clamp(h.DiffuseWM2, 0, h.GHIWM2)
	if skyOnly {
		return p.onPlaneW(s, diffuse, diffuse)
	}
	return p.onPlaneW(s, h.GHIWM2, diffuse)
}

// solarConstant is sunlight above the atmosphere, W/m² facing it.
const solarConstant = 1361

// onPlaneW turns horizontal light, split into its diffuse part, into the power
// a panel at its tilt and compass facing delivers.
func (p Panel) onPlaneW(s Sun, ghi, diffuseHorizontal float64) float64 {
	rad := math.Pi / 180
	sinElev := math.Sin(s.ElevationDeg * rad)
	directHorizontal := ghi - diffuseHorizontal
	// Back out the direct normal component that survives.
	dni := 0.0
	if sinElev > 0.01 {
		// Never more than there is above the atmosphere: an hour the sun rose
		// part way through has its mean light over a sun barely up.
		dni = min(directHorizontal/sinElev, solarConstant)
	}

	tilt := p.TiltDeg * rad
	incidence := sinElev*math.Cos(tilt) +
		math.Cos(s.ElevationDeg*rad)*math.Sin(tilt)*math.Cos((s.AzimuthDeg-p.AzimuthDeg)*rad)

	plane := 0.0
	if incidence > 0 {
		plane += dni * incidence
	}
	// The sky is not evenly bright. Hay and Davies: the clearer it is, the
	// more of its light comes from around the sun and reaches the panel as the
	// beam does, and the rest is even, of which a tilted panel sees less.
	// Taking all of it as even cost a south tilt a tenth of its light in winter.
	// The floor is a sun 3 degrees up: below it the ratio runs away, on light
	// that is an hour's mean rather than that moment's.
	around := max(incidence, 0) / max(sinElev, 0.05)
	clear := clamp(dni/solarConstant, 0, 1)
	plane += diffuseHorizontal * (clear*around + (1-clear)*(1+math.Cos(tilt))/2)
	// Ground reflection, which is the term that stops a steep winter tilt from
	// being penalised as heavily as the sky-view loss alone would suggest.
	// Albedo 0.2 for grass and heather; snow would be three times that, and
	// snow on the ground is exactly when a steep panel earns its keep.
	const albedo = 0.2
	plane += ghi * albedo * (1 - math.Cos(tilt)) / 2

	soiling := p.SoilingFactor
	if soiling <= 0 {
		soiling = 0.9
	}
	eff := p.ChargeEfficiency
	if eff <= 0 {
		eff = 0.95
	}
	return p.PeakW * plane / 1000 * soiling * eff
}
