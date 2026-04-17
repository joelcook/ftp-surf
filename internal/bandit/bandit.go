// Package bandit implements Thompson sampling over Beta-Bernoulli arms with
// graded rewards and optional contextual conditioning. Design constraints:
//
//   - The user has ~1 logged session to start, so marginal (context-less)
//     Thompson sampling must work out of the box under a Beta(1,1) uniform
//     prior. Rewards in [0,1] update alpha and beta as continuous
//     pseudo-counts — the standard move for graded feedback.
//
//   - When a caller passes a context, we back off to the marginal arm unless
//     the conditioned arm has enough pulls to be informative. MinContextPulls
//     controls that threshold.
//
// Persistence is separate (see internal/store/bandit.go). This package is
// pure; callers load arms from the store, sample, and persist updates.
package bandit

import (
	"fmt"
	"math"
	"math/rand/v2"
)

// Arm is a single action with Beta(α, β) belief over its success rate.
// Pulls is informational; the posterior is fully determined by α and β.
type Arm struct {
	Name  string
	Alpha float64
	Beta  float64
	Pulls int
}

// Recommendation is the output of a single Thompson draw.
type Recommendation struct {
	Arm       string
	Draw      float64            // the sampled success rate for the winning arm
	Context   string             // the context_key actually used (possibly "" if we fell back)
	Draws     map[string]float64 // all arm samples for debug
}

// Sample runs Thompson sampling: for each arm, draw θ ~ Beta(α, β); return
// the arm with the largest draw. A nil rng uses global rand/v2.
func Sample(arms []Arm, rng *rand.Rand) Recommendation {
	if len(arms) == 0 {
		return Recommendation{}
	}
	draws := make(map[string]float64, len(arms))
	best := arms[0].Name
	bestDraw := -1.0
	for _, a := range arms {
		d := sampleBeta(rng, a.Alpha, a.Beta)
		draws[a.Name] = d
		if d > bestDraw {
			bestDraw = d
			best = a.Name
		}
	}
	return Recommendation{Arm: best, Draw: bestDraw, Draws: draws}
}

// Update returns a new (α, β) after receiving a graded reward in [0,1].
// α += reward; β += 1 - reward. Values outside [0,1] are clamped.
func Update(a Arm, reward float64) Arm {
	if reward < 0 {
		reward = 0
	}
	if reward > 1 {
		reward = 1
	}
	return Arm{
		Name:  a.Name,
		Alpha: a.Alpha + reward,
		Beta:  a.Beta + (1 - reward),
		Pulls: a.Pulls + 1,
	}
}

// Mean returns the posterior mean E[θ] = α/(α+β).
func (a Arm) Mean() float64 {
	d := a.Alpha + a.Beta
	if d == 0 {
		return 0
	}
	return a.Alpha / d
}

// SizeBucket buckets primary swell height (ft) into sm/md/lg.
func SizeBucket(ft float64) string {
	switch {
	case ft < 2:
		return "sm"
	case ft < 4:
		return "md"
	default:
		return "lg"
	}
}

// DirSector buckets swell direction (degrees) into the eight compass sectors
// that matter at Fort Pierce. Anything pointing away from the break (offshore
// land-side) falls into "oth".
func DirSector(deg float64) string {
	if deg < 0 || math.IsNaN(deg) {
		return "oth"
	}
	d := math.Mod(deg, 360)
	if d < 0 {
		d += 360
	}
	switch {
	case d >= 337.5 || d < 22.5:
		return "N"
	case d < 67.5:
		return "NE"
	case d < 112.5:
		return "E"
	case d < 157.5:
		return "SE"
	case d < 202.5:
		return "S"
	}
	return "oth"
}

// TideBucket buckets tide height (ft) into lo/mid/hi.
func TideBucket(ft float64) string {
	switch {
	case ft < 1:
		return "lo"
	case ft < 2.5:
		return "md"
	default:
		return "hi"
	}
}

// ContextKey is the canonical key for a (size, dir, tide) bucket. Stable
// across runs — serialized directly into bandit_arms.context_key.
func ContextKey(size, dir, tide string) string {
	return fmt.Sprintf("size=%s,dir=%s,tide=%s", size, dir, tide)
}

// Gamma sampling via Marsaglia-Tsang (2000), valid for shape >= 1.
// For shape < 1 we use the classic boost: Gamma(s) = U^(1/s) * Gamma(s+1).
func sampleGamma(rng *rand.Rand, shape float64) float64 {
	if shape < 1 {
		u := randFloat(rng)
		return math.Pow(u, 1.0/shape) * sampleGamma(rng, shape+1)
	}
	d := shape - 1.0/3.0
	c := 1.0 / math.Sqrt(9.0*d)
	for {
		x := randNorm(rng)
		v := 1.0 + c*x
		if v <= 0 {
			continue
		}
		v = v * v * v
		u := randFloat(rng)
		if u < 1.0-0.0331*x*x*x*x {
			return d * v
		}
		if math.Log(u) < 0.5*x*x+d*(1-v+math.Log(v)) {
			return d * v
		}
	}
}

func sampleBeta(rng *rand.Rand, alpha, beta float64) float64 {
	x := sampleGamma(rng, alpha)
	y := sampleGamma(rng, beta)
	if x+y == 0 {
		return 0
	}
	return x / (x + y)
}

func randFloat(rng *rand.Rand) float64 {
	if rng == nil {
		return rand.Float64()
	}
	return rng.Float64()
}

func randNorm(rng *rand.Rand) float64 {
	if rng == nil {
		return rand.NormFloat64()
	}
	return rng.NormFloat64()
}
