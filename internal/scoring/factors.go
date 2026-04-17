package scoring

import "math"

// BaseEnergy returns the pre-multiplier base score and the primary/secondary energies.
// Follows the H²T formula with a period-discount multiplier for short-period chop.
func BaseEnergy(in Inputs, c CoeffSet) (base, primaryEnergy, secondaryEnergy float64) {
	primaryEnergy = energyOf(in.PrimarySwellHFt, in.PrimarySwellPS, c)
	secondaryEnergy = energyOf(in.SecondarySwellHFt, in.SecondarySwellPS, c)
	total := primaryEnergy + secondaryEnergy
	if total <= 0 {
		return 0, primaryEnergy, secondaryEnergy
	}
	base = c.BaseMultiplier * math.Log10(total/c.BaseDivisor+1)
	return
}

func energyOf(hFt, pS float64, c CoeffSet) float64 {
	if hFt <= 0 || pS <= 0 {
		return 0
	}
	return hFt * hFt * pS * PeriodDiscount(pS, c)
}

// PeriodDiscount maps swell period to a [0,1] multiplier capturing that
// short-period windswell doesn't refract cleanly off the jetty.
func PeriodDiscount(pS float64, c CoeffSet) float64 {
	switch {
	case pS < 6:
		return c.PeriodDiscount[0]
	case pS < 7:
		return c.PeriodDiscount[1]
	case pS < 8:
		return c.PeriodDiscount[2]
	default:
		return c.PeriodDiscount[3]
	}
}

// Jetty rewards swell near the jetty bearing (Gaussian around 090°) and scales
// with period since long-period swell wraps around the jetty more aggressively.
func Jetty(in Inputs, c CoeffSet) float64 {
	if in.PrimarySwellHFt <= 0 {
		return 1.0
	}
	delta := angleDelta(in.PrimarySwellDirDeg, c.JettyBearingDeg)
	gaussian := math.Exp(-math.Pow(delta/c.JettySigmaDeg, 2))
	base := c.JettyBaseFactor + c.JettyAmplitude*gaussian
	periodBonus := clamp(
		c.JettyPeriodBase+c.JettyPeriodSlope*in.PrimarySwellPS,
		c.JettyPeriodMin,
		c.JettyPeriodMax,
	)
	return base * periodBonus
}

// Tide scores the piecewise high-tide-preferred curve, plus rising bonus and
// low-tide falling penalty.
func Tide(in Inputs, c CoeffSet) float64 {
	h := in.TideFt
	var f float64
	switch {
	case h < 0:
		f = c.TideVeryLowFactor
	case h < c.TideLowBreakFt:
		f = c.TideLowBase + c.TideLowSlope*(h/c.TideLowBreakFt)
	case h <= c.TideMidHighBreakFt:
		f = c.TideMidBase + c.TideMidSlope*((h-c.TideLowBreakFt)/c.TideLowBreakFt)
	case h <= c.TideHighTopBreakFt:
		f = c.TidePeakFactor + c.TideHighSlope*(h-c.TideMidHighBreakFt)
	default:
		f = c.TideVeryHighStart + c.TideVeryHighSlope*(h-c.TideHighTopBreakFt)
	}
	switch in.TideTrend {
	case TrendRising:
		f *= c.TideRisingBonus
	case TrendFalling:
		if h < c.TideFallingPenaltyMax {
			f *= c.TideFallingPenalty
		}
	}
	return clamp(f, c.TideMin, c.TideMax)
}

// Wind penalizes onshore speeds, rewards offshore, and treats anything under
// WindGlassMaxKt as glass regardless of direction.
func Wind(in Inputs, c CoeffSet) float64 {
	if in.WindSpeedKt < c.WindGlassMaxKt {
		return 1.0
	}
	sector := windSector(in.WindDirDeg, c)
	bracket := windBracket(in.WindSpeedKt, c)
	f := c.WindMultipliers[bracket][sector]
	if in.WindGustKt > 0 && in.WindSpeedKt > 0 && (in.WindGustKt/in.WindSpeedKt) > c.WindGustRatio {
		f *= c.WindGustPenalty
	}
	return f
}

// 0 = offshore, 1 = onshore, 2 = other
func windSector(dir float64, c CoeffSet) int {
	if sectorContains(dir, c.WindOffshoreMinDeg, c.WindOffshoreMaxDeg) {
		return 0
	}
	if sectorContains(dir, c.WindOnshoreMinDeg, c.WindOnshoreMaxDeg) {
		return 1
	}
	return 2
}

// 0: 6-10, 1: 10-15, 2: 15-20, 3: 20+
func windBracket(kt float64, c CoeffSet) int {
	switch {
	case kt < c.WindBreakpointsKt[0]:
		return 0
	case kt < c.WindBreakpointsKt[1]:
		return 1
	case kt < c.WindBreakpointsKt[2]:
		return 2
	default:
		return 3
	}
}

// Shadow attenuates long-period swell from SE/ESE directions that crosses the
// Bahama Bank.
func Shadow(in Inputs, c CoeffSet) float64 {
	if in.PrimarySwellPS < c.ShadowPeriodThresholdS {
		return 1.0
	}
	dir := in.PrimarySwellDirDeg
	for i, brk := range c.ShadowBreakpointsDeg {
		if dir < brk {
			return c.ShadowFactors[i]
		}
	}
	return c.ShadowFactors[len(c.ShadowFactors)-1]
}

// Bar maps bar state to a sandbar quality multiplier.
func Bar(in Inputs, c CoeffSet) float64 {
	if f, ok := c.BarFactors[in.BarState]; ok {
		return f
	}
	return c.BarFactors[BarUnknown]
}

// Generic is a deliberately-naive size-first score used as a comparison baseline.
// It approximates what a coast-wide commercial forecast would produce, so the UI
// can surface "Local: 58 · Generic: 24" and show where local knowledge diverges.
func Generic(in Inputs, c CoeffSet) int {
	combined := math.Max(
		in.PrimarySwellHFt,
		math.Sqrt(in.PrimarySwellHFt*in.PrimarySwellHFt+in.SecondarySwellHFt*in.SecondarySwellHFt),
	)
	g := combined * c.GenericSizeMul
	onshore := sectorContains(in.WindDirDeg, c.WindOnshoreMinDeg, c.WindOnshoreMaxDeg)
	if onshore && in.WindSpeedKt >= c.GenericOnshoreLightKt {
		g *= c.GenericOnshoreLightMul
	}
	if onshore && in.WindSpeedKt >= c.GenericOnshoreHeavyKt {
		g *= c.GenericOnshoreHeavyMul
	}
	return clampInt(int(math.Round(g)), 0, 100)
}
