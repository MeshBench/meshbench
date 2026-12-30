package antenna

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

// Measured is a pattern read from its maker's file: how far below the peak it
// is at each whole degree, in the horizontal cut and in the vertical one.
type Measured struct {
	Label       string  `json:"label,omitempty"`
	GainDBiPeak float64 `json:"-"`
	// HorizontalDB runs clockwise from the front. VerticalDB runs down from the
	// front: 90 is straight down and 270 straight up.
	HorizontalDB []float64 `json:"horizontal_db"`
	VerticalDB   []float64 `json:"vertical_db"`
}

// Name is what the file calls it.
func (m *Measured) Name() string {
	if m.Label != "" {
		return m.Label
	}
	return "measured"
}

// PeakDBi is the gain at its strongest.
func (m *Measured) PeakDBi() float64 { return m.GainDBiPeak }

// GainDBi joins the two cuts: the front half of the vertical cut counts ahead,
// the back half behind, and a share of each between them.
func (m *Measured) GainDBi(azimuthDeg, elevationDeg float64) float64 {
	az := normaliseDeg(azimuthDeg)
	behind := math.Abs(az) / 180
	front := cutAt(m.VerticalDB, -elevationDeg) - cutAt(m.VerticalDB, 0)
	back := cutAt(m.VerticalDB, 180+elevationDeg) - cutAt(m.VerticalDB, 180)
	down := cutAt(m.HorizontalDB, az) + (1-behind)*front + behind*back
	return m.GainDBiPeak - max(down, 0)
}

// cutAt reads a cut between its whole degrees.
func cutAt(cut []float64, deg float64) float64 {
	d := math.Mod(deg, 360)
	if d < 0 {
		d += 360
	}
	i := int(d)
	f := d - float64(i)
	return cut[i%360]*(1-f) + cut[(i+1)%360]*f
}

func (m *Measured) check() error {
	if m == nil || len(m.HorizontalDB) != 360 || len(m.VerticalDB) != 360 {
		return fmt.Errorf("antenna: a measured pattern needs 360 points in each cut")
	}
	return nil
}

// dBd is gain over a dipole.
const dBdToDBi = 2.15

// ReadMSI reads an antenna maker's .msi or .pln file.
func ReadMSI(r io.Reader) (*Measured, error) {
	m := &Measured{GainDBiPeak: math.NaN()}
	in := bufio.NewScanner(r)
	var cut *[]float64
	left := 0
	for in.Scan() {
		f := strings.Fields(in.Text())
		if len(f) == 0 {
			continue
		}
		if left > 0 {
			if err := readPoint(*cut, f); err != nil {
				return nil, err
			}
			left--
			continue
		}
		switch key := strings.ToUpper(f[0]); key {
		case "NAME":
			m.Label = strings.Join(f[1:], " ")
		case "GAIN":
			g, err := readGain(f[1:])
			if err != nil {
				return nil, err
			}
			m.GainDBiPeak = g
		case "HORIZONTAL", "VERTICAL":
			if len(f) < 2 || f[1] != "360" {
				return nil, fmt.Errorf("its %s cut is not 360 points", strings.ToLower(key))
			}
			cut, left = &m.HorizontalDB, 360
			if key == "VERTICAL" {
				cut = &m.VerticalDB
			}
			*cut = make([]float64, 360)
		}
	}
	if err := in.Err(); err != nil {
		return nil, err
	}
	if left > 0 {
		return nil, fmt.Errorf("it stops %d points short", left)
	}
	if err := m.check(); err != nil {
		return nil, fmt.Errorf("it needs a HORIZONTAL and a VERTICAL cut of 360 points")
	}
	if math.IsNaN(m.GainDBiPeak) {
		return nil, fmt.Errorf("it does not give a gain")
	}
	return m, nil
}

// readPoint is one line of a cut: the degree, and how far down it is there.
func readPoint(cut []float64, f []string) error {
	if len(f) < 2 {
		return fmt.Errorf("a point needs an angle and a loss, not %q", strings.Join(f, " "))
	}
	deg, err1 := strconv.ParseFloat(f[0], 64)
	down, err2 := strconv.ParseFloat(f[1], 64)
	if err1 != nil || err2 != nil || deg < 0 || deg > 360 || math.IsNaN(down) || math.IsInf(down, 0) {
		return fmt.Errorf("%q is not an angle and a loss", strings.Join(f, " "))
	}
	// Some makers write the loss as a negative number.
	cut[int(math.Round(deg))%360] = math.Abs(down)
	return nil
}

// readGain is the GAIN line in dBi. With no unit it is over a dipole, which is
// what the format says.
func readGain(f []string) (float64, error) {
	if len(f) == 0 {
		return 0, fmt.Errorf("its gain has no figure")
	}
	low := strings.ToLower(strings.Join(f, ""))
	num := strings.TrimRight(low, "dbi")
	g, err := strconv.ParseFloat(num, 64)
	if err != nil || math.IsNaN(g) || math.Abs(g) > 60 {
		return 0, fmt.Errorf("%q is not a gain", strings.Join(f, " "))
	}
	if strings.HasSuffix(low, "dbi") {
		return g, nil
	}
	return g + dBdToDBi, nil
}
