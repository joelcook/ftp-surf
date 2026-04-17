package scoring

import (
	"encoding/json"
	"fmt"
)

// CoeffSet is the tunable parameter surface for the scoring function.
// Every magic number in the model lives here. A CoeffSet is immutable at
// runtime; calibration flips the active version by inserting a new row
// into coeff_sets and updating the atomic pointer that the scorer reads.
type CoeffSet struct {
	Version string `json:"version"`

	// Base energy
	BaseMultiplier float64    `json:"base_multiplier"`  // 20
	BaseDivisor    float64    `json:"base_divisor"`     // 2
	PeriodDiscount [4]float64 `json:"period_discount"`  // buckets for <6s, 6-7s, 7-8s, >=8s

	// Jetty wedge
	JettyBearingDeg  float64 `json:"jetty_bearing_deg"`  // 90
	JettyBaseFactor  float64 `json:"jetty_base_factor"`  // 0.75
	JettyAmplitude   float64 `json:"jetty_amplitude"`    // 0.45
	JettySigmaDeg    float64 `json:"jetty_sigma_deg"`    // 30
	JettyPeriodBase  float64 `json:"jetty_period_base"`  // 0.80
	JettyPeriodSlope float64 `json:"jetty_period_slope"` // 0.02 per s
	JettyPeriodMin   float64 `json:"jetty_period_min"`   // 0.90
	JettyPeriodMax   float64 `json:"jetty_period_max"`   // 1.15

	// Tide piecewise (anchor points in feet)
	TideVeryLowFactor     float64 `json:"tide_very_low_factor"`      // 0.40 when h<0
	TideLowBase           float64 `json:"tide_low_base"`             // 0.55 at h=0
	TideLowSlope          float64 `json:"tide_low_slope"`            // 0.30 over 1.5 ft
	TideLowBreakFt        float64 `json:"tide_low_break_ft"`         // 1.5
	TideMidBase           float64 `json:"tide_mid_base"`             // 0.85 at h=1.5
	TideMidSlope          float64 `json:"tide_mid_slope"`            // 0.35 over 1.5 ft
	TideMidHighBreakFt    float64 `json:"tide_mid_high_break_ft"`    // 3.0
	TidePeakFactor        float64 `json:"tide_peak_factor"`          // 1.20 at h=3.0
	TideHighTopBreakFt    float64 `json:"tide_high_top_break_ft"`    // 3.5
	TideHighSlope         float64 `json:"tide_high_slope"`           // -0.10 per ft from 3.0→3.5
	TideVeryHighStart     float64 `json:"tide_very_high_start"`      // 1.15 at h=3.5
	TideVeryHighSlope     float64 `json:"tide_very_high_slope"`      // -0.15 per ft
	TideRisingBonus       float64 `json:"tide_rising_bonus"`         // 1.05
	TideFallingPenalty    float64 `json:"tide_falling_penalty"`      // 0.92
	TideFallingPenaltyMax float64 `json:"tide_falling_penalty_max_ft"` // only apply under 1.5 ft
	TideMin               float64 `json:"tide_min"`                  // clamp 0.30
	TideMax               float64 `json:"tide_max"`                  // clamp 1.30

	// Wind
	WindOnshoreMinDeg  float64       `json:"wind_onshore_min_deg"` // 30
	WindOnshoreMaxDeg  float64       `json:"wind_onshore_max_deg"` // 150
	WindOffshoreMinDeg float64       `json:"wind_offshore_min_deg"` // 200
	WindOffshoreMaxDeg float64       `json:"wind_offshore_max_deg"` // 340
	WindGlassMaxKt     float64       `json:"wind_glass_max_kt"`    // 6
	WindBreakpointsKt  [3]float64    `json:"wind_breakpoints_kt"`  // 10, 15, 20
	// WindMultipliers[bracket][sector] where bracket is 0:6-10,1:10-15,2:15-20,3:20+
	// and sector is 0:offshore,1:onshore,2:other.
	WindMultipliers [4][3]float64 `json:"wind_multipliers"`
	WindGustRatio   float64       `json:"wind_gust_ratio"`   // 1.8 gust/speed
	WindGustPenalty float64       `json:"wind_gust_penalty"` // 0.90

	// Bahama shadow
	ShadowPeriodThresholdS float64    `json:"shadow_period_threshold_s"` // 8
	ShadowBreakpointsDeg   [4]float64 `json:"shadow_breakpoints_deg"`    // 100,120,140,160
	ShadowFactors          [5]float64 `json:"shadow_factors"`            // matched to breakpoints

	// Sandbar state
	BarFactors map[BarKind]float64 `json:"bar_factors"`

	// Generic-score comparison
	GenericSizeMul         float64 `json:"generic_size_mul"`          // 12 ft → score
	GenericOnshoreLightMul float64 `json:"generic_onshore_light_mul"` // 0.55 at 4kt+
	GenericOnshoreHeavyMul float64 `json:"generic_onshore_heavy_mul"` // 0.60 further at 10kt+
	GenericOnshoreLightKt  float64 `json:"generic_onshore_light_kt"`  // 4
	GenericOnshoreHeavyKt  float64 `json:"generic_onshore_heavy_kt"`  // 10
}

// DefaultV1 is the hand-tuned starting coefficient set, transcribed from
// fp-knowledge/10-forecast-model.md.
func DefaultV1() CoeffSet {
	return CoeffSet{
		Version: "v1.1-hand",

		BaseMultiplier: 28,
		BaseDivisor:    2,
		PeriodDiscount: [4]float64{0.30, 0.60, 0.85, 1.00},

		JettyBearingDeg:  90,
		JettyBaseFactor:  0.75,
		JettyAmplitude:   0.45,
		JettySigmaDeg:    30,
		JettyPeriodBase:  0.80,
		JettyPeriodSlope: 0.02,
		JettyPeriodMin:   0.90,
		JettyPeriodMax:   1.15,

		TideVeryLowFactor:     0.40,
		TideLowBase:           0.55,
		TideLowSlope:          0.30,
		TideLowBreakFt:        1.5,
		TideMidBase:           0.85,
		TideMidSlope:          0.35,
		TideMidHighBreakFt:    3.0,
		TidePeakFactor:        1.20,
		TideHighTopBreakFt:    3.5,
		TideHighSlope:         -0.10,
		TideVeryHighStart:     1.15,
		TideVeryHighSlope:     -0.15,
		TideRisingBonus:       1.05,
		TideFallingPenalty:    0.92,
		TideFallingPenaltyMax: 1.5,
		TideMin:               0.30,
		TideMax:               1.30,

		WindOnshoreMinDeg:  30,
		WindOnshoreMaxDeg:  150,
		WindOffshoreMinDeg: 200,
		WindOffshoreMaxDeg: 340,
		WindGlassMaxKt:     6,
		WindBreakpointsKt:  [3]float64{10, 15, 20},
		WindMultipliers: [4][3]float64{
			{1.10, 0.85, 0.95}, // 6-10 kt
			{1.05, 0.65, 0.85}, // 10-15
			{0.90, 0.40, 0.65}, // 15-20
			{0.70, 0.20, 0.40}, // 20+
		},
		WindGustRatio:   1.8,
		WindGustPenalty: 0.90,

		ShadowPeriodThresholdS: 8,
		ShadowBreakpointsDeg:   [4]float64{100, 120, 140, 160},
		ShadowFactors:          [5]float64{1.00, 0.90, 0.75, 0.60, 0.40},

		BarFactors: map[BarKind]float64{
			BarPostBypass: 1.15,
			BarNormal:     1.00,
			BarPreDredge:  0.85,
			BarStormReset: 0.80,
			BarUnknown:    1.00,
		},

		GenericSizeMul:         12,
		GenericOnshoreLightMul: 0.55,
		GenericOnshoreHeavyMul: 0.60,
		GenericOnshoreLightKt:  4,
		GenericOnshoreHeavyKt:  10,
	}
}

// MarshalJSON / UnmarshalJSON round-trip a CoeffSet through the coeff_sets.json column.
// Using the default json marshaller is fine; this is here only so callers can make
// sure the shape is stable for a Python sidecar.
func (c CoeffSet) JSON() (string, error) {
	b, err := json.Marshal(c)
	if err != nil {
		return "", fmt.Errorf("coeff marshal: %w", err)
	}
	return string(b), nil
}

func CoeffsFromJSON(s string) (CoeffSet, error) {
	var c CoeffSet
	if err := json.Unmarshal([]byte(s), &c); err != nil {
		return CoeffSet{}, fmt.Errorf("coeff unmarshal: %w", err)
	}
	return c, nil
}
