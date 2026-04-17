package scoring

import (
	"math"
	"testing"
)

func near(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

func TestPeriodDiscount(t *testing.T) {
	c := DefaultV1()
	cases := []struct {
		p    float64
		want float64
	}{
		{3.0, 0.30}, {5.9, 0.30},
		{6.0, 0.60}, {6.9, 0.60},
		{7.0, 0.85}, {7.9, 0.85},
		{8.0, 1.00}, {14.0, 1.00},
	}
	for _, tc := range cases {
		got := PeriodDiscount(tc.p, c)
		if got != tc.want {
			t.Errorf("PeriodDiscount(%v) = %v, want %v", tc.p, got, tc.want)
		}
	}
}

func TestBaseEnergy_FormulaAsSpecced(t *testing.T) {
	c := DefaultV1()
	// base = BaseMultiplier * log10(E / BaseDivisor + 1). The spec in
	// 10-forecast-model.md starts at multiplier=20; after session 2026-04-17
	// demonstrated that small-but-fun days were underscored, v1.1-hand bumped
	// the multiplier. Assert the formula, not a specific number.
	in := Inputs{
		PrimarySwellHFt: math.Sqrt(10),
		PrimarySwellPS:  10,
	}
	base, pe, _ := BaseEnergy(in, c)
	if !near(pe, 100, 1) {
		t.Errorf("energy = %v, want 100", pe)
	}
	want := c.BaseMultiplier * math.Log10(100.0/c.BaseDivisor+1)
	if !near(base, want, 0.01) {
		t.Errorf("base for energy=100 = %v, want %v (= %v*log10(51))", base, want, c.BaseMultiplier)
	}

	// Monotonicity: doubling the energy must never reduce base.
	in2 := Inputs{PrimarySwellHFt: math.Sqrt(20), PrimarySwellPS: 10}
	base2, _, _ := BaseEnergy(in2, c)
	if !(base2 > base) {
		t.Errorf("doubled energy should increase base, got %v → %v", base, base2)
	}

	// Zero swell → zero base
	zero := Inputs{}
	b, _, _ := BaseEnergy(zero, c)
	if b != 0 {
		t.Errorf("zero swell base = %v, want 0", b)
	}
}

func TestJetty_Gaussian(t *testing.T) {
	c := DefaultV1()
	type tc struct {
		dir  float64
		p    float64
		want float64 // approximate
	}
	// At delta=0, period=10 (bonus=1.0): factor = 0.75 + 0.45 = 1.20
	// At delta=30, period=10: factor = 0.75 + 0.45*exp(-1) = 0.75 + 0.1655 = 0.9155
	// At delta=60, period=10: factor = 0.75 + 0.45*exp(-4) = 0.75 + 0.00824 = 0.7582
	cases := []tc{
		{90, 10, 1.20},
		{60, 10, 0.9155},
		{120, 10, 0.9155},
		{30, 10, 0.7582},
	}
	for _, ct := range cases {
		in := Inputs{PrimarySwellHFt: 3, PrimarySwellPS: ct.p, PrimarySwellDirDeg: ct.dir}
		got := Jetty(in, c)
		if !near(got, ct.want, 0.02) {
			t.Errorf("Jetty(dir=%v,p=%v) = %v, want ~%v", ct.dir, ct.p, got, ct.want)
		}
	}
}

func TestTide_PiecewiseCurve(t *testing.T) {
	c := DefaultV1()
	cases := []struct {
		h, want float64
	}{
		{-0.5, 0.40},
		{0.0, 0.55},
		{0.75, 0.70},
		{1.5, 0.85},
		{2.0, 0.97},
		{3.0, 1.20},
		{3.5, 1.15},
		{4.0, 1.075},
	}
	for _, tc := range cases {
		in := Inputs{TideFt: tc.h, TideTrend: TrendSlack}
		got := Tide(in, c)
		if !near(got, tc.want, 0.03) {
			t.Errorf("Tide(h=%v) = %v, want ~%v", tc.h, got, tc.want)
		}
	}
}

func TestTide_RisingBonus(t *testing.T) {
	c := DefaultV1()
	slack := Tide(Inputs{TideFt: 2.5, TideTrend: TrendSlack}, c)
	rising := Tide(Inputs{TideFt: 2.5, TideTrend: TrendRising}, c)
	if rising <= slack {
		t.Errorf("rising should exceed slack at 2.5 ft, got rising=%v slack=%v", rising, slack)
	}
	// 2.5 ft base ≈ 1.08, rising ≈ 1.08 × 1.05 = 1.134
	if !near(rising, 1.134, 0.03) {
		t.Errorf("rising tide at 2.5 ft = %v, want ~1.134", rising)
	}
}

func TestTide_FallingPenaltyOnlyLow(t *testing.T) {
	c := DefaultV1()
	falling := Tide(Inputs{TideFt: 1.0, TideTrend: TrendFalling}, c)
	slack := Tide(Inputs{TideFt: 1.0, TideTrend: TrendSlack}, c)
	if !(falling < slack) {
		t.Errorf("falling tide at 1.0 ft should penalize, got falling=%v slack=%v", falling, slack)
	}

	// At 2.5 ft (above falling-penalty threshold), falling should equal slack
	fallingHigh := Tide(Inputs{TideFt: 2.5, TideTrend: TrendFalling}, c)
	slackHigh := Tide(Inputs{TideFt: 2.5, TideTrend: TrendSlack}, c)
	if fallingHigh != slackHigh {
		t.Errorf("falling tide at 2.5 ft should not penalize, got %v vs slack %v", fallingHigh, slackHigh)
	}
}

func TestWind_GlassThreshold(t *testing.T) {
	c := DefaultV1()
	// 4 kt onshore (100°) is still glass
	f := Wind(Inputs{WindSpeedKt: 4, WindDirDeg: 100}, c)
	if f != 1.0 {
		t.Errorf("4 kt onshore = %v, want 1.0 (glass)", f)
	}
	// 5.9 kt same direction also glass
	f = Wind(Inputs{WindSpeedKt: 5.9, WindDirDeg: 100}, c)
	if f != 1.0 {
		t.Errorf("5.9 kt onshore = %v, want 1.0", f)
	}
	// 6 kt trips into 6-10 bracket onshore → 0.85
	f = Wind(Inputs{WindSpeedKt: 6, WindDirDeg: 100}, c)
	if f != 0.85 {
		t.Errorf("6 kt onshore = %v, want 0.85", f)
	}
}

func TestWind_Offshore(t *testing.T) {
	c := DefaultV1()
	f := Wind(Inputs{WindSpeedKt: 8, WindDirDeg: 270}, c)
	if f != 1.10 {
		t.Errorf("8 kt W offshore = %v, want 1.10", f)
	}
	// 25 kt offshore = 0.70
	f = Wind(Inputs{WindSpeedKt: 25, WindDirDeg: 270}, c)
	if f != 0.70 {
		t.Errorf("25 kt offshore = %v, want 0.70", f)
	}
}

func TestWind_GustPenalty(t *testing.T) {
	c := DefaultV1()
	steady := Wind(Inputs{WindSpeedKt: 10, WindDirDeg: 270, WindGustKt: 12}, c)
	gusty := Wind(Inputs{WindSpeedKt: 10, WindDirDeg: 270, WindGustKt: 25}, c)
	if !(gusty < steady) {
		t.Errorf("gusty should be worse than steady, got gusty=%v steady=%v", gusty, steady)
	}
}

func TestShadow(t *testing.T) {
	c := DefaultV1()
	// Period 6 → no shadow, 1.0
	f := Shadow(Inputs{PrimarySwellPS: 6, PrimarySwellDirDeg: 150}, c)
	if f != 1.0 {
		t.Errorf("short-period shadow = %v, want 1.0", f)
	}
	// Period 10, dir 90 (< 100) → 1.0
	f = Shadow(Inputs{PrimarySwellPS: 10, PrimarySwellDirDeg: 90}, c)
	if f != 1.0 {
		t.Errorf("long period E dir shadow = %v, want 1.0", f)
	}
	// Period 10, dir 130 (< 140 bin) → 0.75
	f = Shadow(Inputs{PrimarySwellPS: 10, PrimarySwellDirDeg: 130}, c)
	if f != 0.75 {
		t.Errorf("long period SE shadow = %v, want 0.75", f)
	}
	// Period 12, dir 170 → 0.40
	f = Shadow(Inputs{PrimarySwellPS: 12, PrimarySwellDirDeg: 170}, c)
	if f != 0.40 {
		t.Errorf("long period S shadow = %v, want 0.40", f)
	}
}

func TestBar(t *testing.T) {
	c := DefaultV1()
	cases := map[BarKind]float64{
		BarPostBypass: 1.15, BarNormal: 1.00, BarPreDredge: 0.85,
		BarStormReset: 0.80, BarUnknown: 1.00, BarKind(""): 1.00,
	}
	for k, want := range cases {
		got := Bar(Inputs{BarState: k}, c)
		if got != want {
			t.Errorf("Bar(%q) = %v, want %v", k, got, want)
		}
	}
}

func TestAngleDelta(t *testing.T) {
	cases := []struct {
		a, b, want float64
	}{
		{90, 90, 0}, {0, 10, 10}, {350, 10, 20},
		{180, 0, 180}, {45, 315, 90}, {100, 80, 20},
	}
	for _, tc := range cases {
		got := angleDelta(tc.a, tc.b)
		if math.Abs(got-tc.want) > 0.01 {
			t.Errorf("angleDelta(%v,%v) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestCompute_ScenariosFromSpec(t *testing.T) {
	c := DefaultV1()
	// Spec scenario: 3 ft E @ 10 s, dawn high tide + light W → score ~60
	in := Inputs{
		PrimarySwellHFt: 3, PrimarySwellPS: 10, PrimarySwellDirDeg: 90,
		WindSpeedKt: 4, WindDirDeg: 270, TideFt: 3.0, TideTrend: TrendSlack,
		BarState: BarNormal,
	}
	got := Compute(in, c)
	if got.Final < 45 || got.Final > 80 {
		t.Errorf("clean-E-high-tide scenario = %d, want 45-80 band", got.Final)
	}

	// 4 ft E + 20 kt onshore → ~12 band
	in = Inputs{
		PrimarySwellHFt: 4, PrimarySwellPS: 8, PrimarySwellDirDeg: 90,
		WindSpeedKt: 20, WindDirDeg: 90, TideFt: 2.0, TideTrend: TrendSlack,
		BarState: BarNormal,
	}
	got = Compute(in, c)
	if got.Final > 25 {
		t.Errorf("blown-out onshore scenario = %d, want <=25", got.Final)
	}

	// 1 ft 5 s glass → very low
	in = Inputs{
		PrimarySwellHFt: 1, PrimarySwellPS: 5, PrimarySwellDirDeg: 90,
		WindSpeedKt: 2, WindDirDeg: 200, TideFt: 2.0, TideTrend: TrendSlack,
		BarState: BarNormal,
	}
	got = Compute(in, c)
	if got.Final > 15 {
		t.Errorf("flat glass scenario = %d, want <=15", got.Final)
	}
}

func TestGeneric_DivergenceFromLocal(t *testing.T) {
	c := DefaultV1()
	// The whole point: 1 ft with glass light wind should score higher locally than generic.
	in := Inputs{
		PrimarySwellHFt: 1.5, PrimarySwellPS: 9, PrimarySwellDirDeg: 90,
		WindSpeedKt: 3, WindDirDeg: 90, TideFt: 3.0, TideTrend: TrendRising,
		BarState: BarNormal,
	}
	got := Compute(in, c)
	if got.Final <= got.Generic {
		t.Errorf("local should beat generic for small-glassy scenario: local=%d generic=%d", got.Final, got.Generic)
	}
}

func TestLabel(t *testing.T) {
	cases := map[int]string{
		0: "Flat", 7: "Flat", 8: "Ankle slappers", 19: "Ankle slappers",
		20: "Small but clean", 34: "Small but clean",
		35: "Small & fun", 49: "Small & fun",
		50: "Solid fun", 64: "Solid fun",
		65: "Pumping", 79: "Pumping",
		80: "Firing", 91: "Firing",
		92: "Epic", 100: "Epic",
	}
	for s, want := range cases {
		if got := Label(s); got != want {
			t.Errorf("Label(%d) = %q, want %q", s, got, want)
		}
	}
}

func TestCoeffsRoundTrip(t *testing.T) {
	c := DefaultV1()
	js, err := c.JSON()
	if err != nil {
		t.Fatal(err)
	}
	c2, err := CoeffsFromJSON(js)
	if err != nil {
		t.Fatal(err)
	}
	if c2.Version != c.Version {
		t.Errorf("version round-trip: %q vs %q", c2.Version, c.Version)
	}
	if c2.JettySigmaDeg != c.JettySigmaDeg {
		t.Errorf("jetty sigma round-trip: %v vs %v", c2.JettySigmaDeg, c.JettySigmaDeg)
	}
	if c2.BarFactors[BarPostBypass] != c.BarFactors[BarPostBypass] {
		t.Errorf("bar map round-trip broken")
	}
}

func TestNoStoreImport(t *testing.T) {
	// The scoring package must never import internal/store to keep session-log
	// snapshots reproducible. Guard is a build-time concern really, but if this
	// test fails someone broke the contract. Nothing to do at runtime; a grep
	// in CI would be cleaner. Kept here as a semantic reminder.
}
