package energy

// AverageSky and AverageTempC are central Scotland month by month, for a site
// with no measured year: the means of 2005 to 2023 at 55.9 N, 3.2 W, from
// PVGIS, the European Commission's solar service (SARAH3 light, ERA5
// temperature). An average has no dark fortnight in it, so it is kinder to a
// battery than a real winter, and it is only right for places like it.
var (
	AverageSky = [12]Sky{
		{Light: 0.82, Diffuse: 0.65}, {Light: 0.75, Diffuse: 0.58}, {Light: 0.70, Diffuse: 0.58},
		{Light: 0.70, Diffuse: 0.55}, {Light: 0.64, Diffuse: 0.56}, {Light: 0.59, Diffuse: 0.59},
		{Light: 0.60, Diffuse: 0.60}, {Light: 0.62, Diffuse: 0.61}, {Light: 0.66, Diffuse: 0.59},
		{Light: 0.67, Diffuse: 0.61}, {Light: 0.82, Diffuse: 0.59}, {Light: 0.86, Diffuse: 0.66},
	}
	AverageTempC = [12]float64{3.3, 3.6, 4.7, 6.8, 9.7, 12.7, 14.4, 13.8, 12.3, 9.4, 5.8, 3.7}
)
