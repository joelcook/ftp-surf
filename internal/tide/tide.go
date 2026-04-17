// Package tide turns a sequence of NOAA CO-OPS H/L predictions into a
// continuous height and trend at any point in time via cosine interpolation
// between adjacent extremes. That's the standard hydrographic first-order
// approximation and is well under 0.1 ft error at Fort Pierce's
// semidiurnal pattern.
package tide

import (
	"math"
	"sort"
	"time"
)

type Extreme struct {
	Time  time.Time
	Level float64 // feet above datum (whatever datum the predictions are in)
	Kind  string  // "H" or "L"
}

type Trend string

const (
	TrendRising  Trend = "rising"
	TrendFalling Trend = "falling"
	TrendSlack   Trend = "slack"
)

// SlackWindow is how close to an extreme we consider the tide "slack".
// 30 min is coarse but right-sized for a break that reacts on 1-2 hr timescales.
var SlackWindow = 30 * time.Minute

// Interpolate returns the level (ft) and trend at `at`, given extremes
// sorted ascending by Time. Returns ok=false if `at` is outside the [first, last]
// range or extremes is too short.
func Interpolate(at time.Time, extremes []Extreme) (levelFt float64, trend Trend, ok bool) {
	if len(extremes) < 2 {
		return 0, "", false
	}
	i := sort.Search(len(extremes), func(i int) bool {
		return extremes[i].Time.After(at) || extremes[i].Time.Equal(at)
	})
	if i == 0 {
		if extremes[0].Time.Equal(at) {
			return extremes[0].Level, extremeTrend(extremes[0], extremes[1]), true
		}
		return 0, "", false
	}
	if i >= len(extremes) {
		return 0, "", false
	}
	t1, t2 := extremes[i-1], extremes[i]
	dt := t2.Time.Sub(t1.Time).Seconds()
	if dt <= 0 {
		return 0, "", false
	}
	p := at.Sub(t1.Time).Seconds() / dt
	levelFt = (t1.Level+t2.Level)/2 + (t1.Level-t2.Level)/2*math.Cos(math.Pi*p)

	switch {
	case absDur(at.Sub(t1.Time)) <= SlackWindow || absDur(t2.Time.Sub(at)) <= SlackWindow:
		trend = TrendSlack
	case t2.Level > t1.Level:
		trend = TrendRising
	default:
		trend = TrendFalling
	}
	return levelFt, trend, true
}

func extremeTrend(cur, next Extreme) Trend {
	if next.Level > cur.Level {
		return TrendRising
	}
	return TrendFalling
}

func absDur(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}
