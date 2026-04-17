package bandit

import (
	"math"
	"math/rand/v2"
	"testing"
)

func TestUpdate_ClampsAndShifts(t *testing.T) {
	a := Arm{Name: "x", Alpha: 1, Beta: 1, Pulls: 0}
	a = Update(a, 1.0)
	if a.Alpha != 2 || a.Beta != 1 || a.Pulls != 1 {
		t.Fatalf("full-success: got α=%v β=%v pulls=%d", a.Alpha, a.Beta, a.Pulls)
	}
	a = Update(a, 0.0)
	if a.Alpha != 2 || a.Beta != 2 {
		t.Fatalf("full-fail: got α=%v β=%v", a.Alpha, a.Beta)
	}
	a = Update(a, 0.5)
	if math.Abs(a.Alpha-2.5) > 1e-9 || math.Abs(a.Beta-2.5) > 1e-9 {
		t.Fatalf("half: got α=%v β=%v", a.Alpha, a.Beta)
	}
	// Clamp out-of-range.
	a = Update(a, 1.5)
	if a.Alpha != 3.5 || math.Abs(a.Beta-2.5) > 1e-9 {
		t.Fatalf("clamp upper: got α=%v β=%v", a.Alpha, a.Beta)
	}
}

func TestMean_ApproachesTrueRateAfterManyUpdates(t *testing.T) {
	// Simulate an arm with true success rate 0.8. After many pulls the
	// posterior mean should converge near that.
	rng := rand.New(rand.NewPCG(1, 2))
	a := Arm{Name: "x", Alpha: 1, Beta: 1}
	for i := 0; i < 500; i++ {
		r := 0.0
		if rng.Float64() < 0.8 {
			r = 1.0
		}
		a = Update(a, r)
	}
	if math.Abs(a.Mean()-0.8) > 0.05 {
		t.Fatalf("expected mean ≈ 0.8, got %.3f", a.Mean())
	}
}

func TestSample_PrefersBetterArmOverMany(t *testing.T) {
	// Strongly-separated arms: "good" has posterior ~0.9, "bad" ~0.1.
	// Thompson should pick "good" most of the time.
	arms := []Arm{
		{Name: "bad", Alpha: 2, Beta: 18, Pulls: 20},
		{Name: "good", Alpha: 18, Beta: 2, Pulls: 20},
	}
	rng := rand.New(rand.NewPCG(3, 4))
	good := 0
	for i := 0; i < 1000; i++ {
		rec := Sample(arms, rng)
		if rec.Arm == "good" {
			good++
		}
	}
	if good < 900 {
		t.Fatalf("expected good arm >=900/1000 times, got %d", good)
	}
}

func TestSample_EmptyArms(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 6))
	rec := Sample(nil, rng)
	if rec.Arm != "" {
		t.Fatalf("empty arms should return empty arm, got %q", rec.Arm)
	}
}

func TestSampleBeta_InRange(t *testing.T) {
	// For a range of (α, β), Beta samples must land in [0, 1].
	rng := rand.New(rand.NewPCG(7, 8))
	params := [][2]float64{{1, 1}, {2, 5}, {5, 2}, {0.5, 0.5}, {10, 10}, {100, 1}}
	for _, p := range params {
		for i := 0; i < 200; i++ {
			v := sampleBeta(rng, p[0], p[1])
			if v < 0 || v > 1 || math.IsNaN(v) {
				t.Fatalf("Beta(%v,%v) out of range: %v", p[0], p[1], v)
			}
		}
	}
}

func TestDirSector_AroundCompass(t *testing.T) {
	cases := map[float64]string{
		0: "N", 10: "N", 350: "N",
		30: "NE", 60: "NE",
		90: "E", 100: "E",
		120: "SE", 150: "SE",
		180: "S", 200: "S",
		220: "oth", 270: "oth", 300: "oth",
	}
	for deg, want := range cases {
		if got := DirSector(deg); got != want {
			t.Errorf("DirSector(%v) = %q, want %q", deg, got, want)
		}
	}
}

func TestSizeTide_Buckets(t *testing.T) {
	if SizeBucket(1.9) != "sm" || SizeBucket(3.5) != "md" || SizeBucket(4.0) != "lg" {
		t.Fatal("SizeBucket boundary")
	}
	if TideBucket(0.9) != "lo" || TideBucket(2.4) != "md" || TideBucket(2.5) != "hi" {
		t.Fatal("TideBucket boundary")
	}
}

func TestContextKey_Stable(t *testing.T) {
	if ContextKey("sm", "NE", "hi") != "size=sm,dir=NE,tide=hi" {
		t.Fatal("ContextKey format drift")
	}
}
