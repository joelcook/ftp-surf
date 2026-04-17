package scoring

import "fmt"

// Reasoning emits a short list of human-readable sentences describing which
// factors meaningfully moved the score. The bullets are auditable: if the
// score feels wrong, the narrative should reveal which factor drove it.
func Reasoning(in Inputs, c CoeffSet, base, jetty, tide, wind, shadow, bar float64) []string {
	var out []string

	if base < 8 {
		out = append(out, fmt.Sprintf("base energy is low (%.0f) — small or short-period swell", base))
	} else if base > 40 {
		out = append(out, fmt.Sprintf("base energy is strong (%.0f)", base))
	}

	delta := angleDelta(in.PrimarySwellDirDeg, c.JettyBearingDeg)
	if jetty > 1.15 {
		out = append(out, fmt.Sprintf("primary swell at %.0f° is %.0f° off the jetty sweet spot — wedge is active", in.PrimarySwellDirDeg, delta))
	} else if jetty < 0.90 && in.PrimarySwellHFt > 0 {
		out = append(out, fmt.Sprintf("primary swell at %.0f° is too far off jetty axis (%.0f° delta)", in.PrimarySwellDirDeg, delta))
	}

	if tide > 1.10 {
		out = append(out, fmt.Sprintf("tide at %.1f ft is in the high-water sweet spot", in.TideFt))
	} else if tide < 0.75 {
		out = append(out, fmt.Sprintf("tide at %.1f ft is too low for the preferred high-water pattern", in.TideFt))
	} else if in.TideTrend == TrendRising && tide > 1.0 {
		out = append(out, "rising tide boosts quality")
	}

	if in.WindSpeedKt < c.WindGlassMaxKt {
		out = append(out, fmt.Sprintf("wind %.0f kt is under the 6 kt glass threshold — effectively glass", in.WindSpeedKt))
	} else if wind > 1.02 {
		out = append(out, fmt.Sprintf("wind %.0f kt from %.0f° is offshore-favorable", in.WindSpeedKt, in.WindDirDeg))
	} else if wind < 0.75 {
		out = append(out, fmt.Sprintf("wind %.0f kt from %.0f° is onshore and penalizing quality", in.WindSpeedKt, in.WindDirDeg))
	}

	if shadow < 0.85 {
		out = append(out, fmt.Sprintf("Bahama Bank is shadowing %.0f° long-period swell", in.PrimarySwellDirDeg))
	}

	switch in.BarState {
	case BarPostBypass:
		out = append(out, "sandbars freshly fed by recent USACE bypass")
	case BarPreDredge:
		out = append(out, "sandbars are worn — late in the dredging cycle")
	case BarStormReset:
		out = append(out, "sandbars recently reset by a storm")
	}

	if len(out) == 0 {
		out = append(out, "all factors near neutral")
	}
	return out
}
