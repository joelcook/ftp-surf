package tide

import (
	"math"
	"testing"
	"time"
)

func near(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

func TestInterpolate_BoundaryAndMidpoint(t *testing.T) {
	t1 := time.Date(2026, 4, 17, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 4, 17, 6, 0, 0, 0, time.UTC)
	extremes := []Extreme{
		{Time: t1, Level: 3.0, Kind: "H"},
		{Time: t2, Level: -0.5, Kind: "L"},
	}

	l, trend, ok := Interpolate(t1, extremes)
	if !ok {
		t.Fatal("expected ok at boundary")
	}
	if !near(l, 3.0, 0.01) {
		t.Errorf("level at t1 = %v, want 3.0", l)
	}
	if trend != TrendFalling {
		t.Errorf("trend at t1 = %v, want falling", trend)
	}

	mid := t1.Add(3 * time.Hour)
	l, trend, ok = Interpolate(mid, extremes)
	if !ok {
		t.Fatal("expected ok at midpoint")
	}
	expect := (3.0 + -0.5) / 2
	if !near(l, expect, 0.01) {
		t.Errorf("midpoint level = %v, want %v", l, expect)
	}
	if trend != TrendFalling {
		t.Errorf("midpoint trend = %v, want falling", trend)
	}

	l, _, ok = Interpolate(t2, extremes)
	if !ok {
		t.Fatal("expected ok at t2")
	}
	if !near(l, -0.5, 0.01) {
		t.Errorf("level at t2 = %v, want -0.5", l)
	}
}

func TestInterpolate_SlackNearExtreme(t *testing.T) {
	t1 := time.Date(2026, 4, 17, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 4, 17, 6, 0, 0, 0, time.UTC)
	extremes := []Extreme{
		{Time: t1, Level: 3.0, Kind: "H"},
		{Time: t2, Level: -0.5, Kind: "L"},
	}
	// 15 min before t2 should be slack
	l, trend, ok := Interpolate(t2.Add(-15*time.Minute), extremes)
	if !ok {
		t.Fatal("ok expected")
	}
	if trend != TrendSlack {
		t.Errorf("slack window: got %v", trend)
	}
	_ = l
}

func TestInterpolate_Rising(t *testing.T) {
	t1 := time.Date(2026, 4, 17, 6, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 4, 17, 12, 0, 0, 0, time.UTC)
	extremes := []Extreme{
		{Time: t1, Level: -0.1, Kind: "L"},
		{Time: t2, Level: 2.9, Kind: "H"},
	}
	mid := t1.Add(3 * time.Hour)
	l, trend, ok := Interpolate(mid, extremes)
	if !ok {
		t.Fatal("ok")
	}
	if trend != TrendRising {
		t.Errorf("trend = %v, want rising", trend)
	}
	if !(l > -0.1 && l < 2.9) {
		t.Errorf("level %v not between extremes", l)
	}
}

func TestInterpolate_OutOfRange(t *testing.T) {
	t1 := time.Date(2026, 4, 17, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 4, 17, 6, 0, 0, 0, time.UTC)
	extremes := []Extreme{
		{Time: t1, Level: 3.0, Kind: "H"},
		{Time: t2, Level: -0.5, Kind: "L"},
	}
	_, _, ok := Interpolate(t1.Add(-time.Hour), extremes)
	if ok {
		t.Error("expected not-ok before first extreme")
	}
	_, _, ok = Interpolate(t2.Add(time.Hour), extremes)
	if ok {
		t.Error("expected not-ok after last extreme")
	}
}
