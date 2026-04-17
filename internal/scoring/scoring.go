// Package scoring turns a snapshot of ocean + atmospheric conditions at
// Fort Pierce Inlet into a 0–100 quality score plus the full factor
// breakdown. It has no side effects, no I/O, and no dependencies on
// internal/store — it's the pure core of the model so that calibration,
// tests, and Python can all drive it from the same inputs.
package scoring

import (
	"math"
	"time"
)

type TrendKind string

const (
	TrendRising  TrendKind = "rising"
	TrendFalling TrendKind = "falling"
	TrendSlack   TrendKind = "slack"
)

type BarKind string

const (
	BarPostBypass BarKind = "post-bypass"
	BarNormal     BarKind = "normal"
	BarPreDredge  BarKind = "pre-dredge"
	BarStormReset BarKind = "storm-reset"
	BarUnknown    BarKind = "unknown"
)

// Inputs is everything the scorer needs about the ocean at `At`.
// All heights in feet, periods in seconds, directions in degrees true
// "from", wind speed in knots. Zero-value NaN for a missing signal.
type Inputs struct {
	At time.Time

	PrimarySwellHFt   float64
	PrimarySwellPS    float64
	PrimarySwellDirDeg float64

	SecondarySwellHFt   float64
	SecondarySwellPS    float64
	SecondarySwellDirDeg float64

	WindSpeedKt float64
	WindDirDeg  float64
	WindGustKt  float64 // 0 if unknown

	TideFt    float64
	TideTrend TrendKind

	BarState BarKind
}

type FactorBreakdown struct {
	Base            float64 `json:"base"`
	Jetty           float64 `json:"jetty"`
	Tide            float64 `json:"tide"`
	Wind            float64 `json:"wind"`
	Shadow          float64 `json:"shadow"`
	Bar             float64 `json:"bar"`
	PrimaryEnergy   float64 `json:"primary_energy"`
	SecondaryEnergy float64 `json:"secondary_energy"`
	TotalEnergy     float64 `json:"total_energy"`
}

type Score struct {
	Final         int             `json:"final"`
	Generic       int             `json:"generic"`
	Factors       FactorBreakdown `json:"factors"`
	Reasoning     []string        `json:"reasoning"`
	CoeffsVersion string          `json:"coeffs_version"`
}

// Compute is the top-level entry point: given a snapshot and a coefficient
// set, produce a Score. It is a pure function; the same inputs always
// produce the same outputs.
func Compute(in Inputs, c CoeffSet) Score {
	base, pe, se := BaseEnergy(in, c)
	jetty := Jetty(in, c)
	tide := Tide(in, c)
	wind := Wind(in, c)
	shadow := Shadow(in, c)
	bar := Bar(in, c)

	raw := base * jetty * tide * wind * shadow * bar
	final := clampInt(int(math.Round(raw)), 0, 100)

	return Score{
		Final:   final,
		Generic: Generic(in, c),
		Factors: FactorBreakdown{
			Base:            base,
			Jetty:           jetty,
			Tide:            tide,
			Wind:            wind,
			Shadow:          shadow,
			Bar:             bar,
			PrimaryEnergy:   pe,
			SecondaryEnergy: se,
			TotalEnergy:     pe + se,
		},
		Reasoning:     Reasoning(in, c, base, jetty, tide, wind, shadow, bar),
		CoeffsVersion: c.Version,
	}
}

// Label maps a 0-100 score to the qualitative bucket from 10-forecast-model.md.
func Label(final int) string {
	switch {
	case final < 8:
		return "Flat"
	case final < 20:
		return "Ankle slappers"
	case final < 35:
		return "Small but clean"
	case final < 50:
		return "Small & fun"
	case final < 65:
		return "Solid fun"
	case final < 80:
		return "Pumping"
	case final < 92:
		return "Firing"
	default:
		return "Epic"
	}
}

func clamp(x, lo, hi float64) float64 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

func clampInt(x, lo, hi int) int {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

// angleDelta returns the smallest unsigned angle difference in degrees, 0-180.
func angleDelta(a, b float64) float64 {
	d := math.Mod(math.Abs(a-b), 360)
	if d > 180 {
		d = 360 - d
	}
	return d
}

// sectorContains treats [lo, hi] as a closed interval on the compass.
// If hi < lo, the interval wraps through 0°.
func sectorContains(deg, lo, hi float64) bool {
	if lo <= hi {
		return deg >= lo && deg <= hi
	}
	return deg >= lo || deg <= hi
}
