# 10 · Forecast Model

The structure of a break-specific surf-quality scoring model for Fort Pierce Inlet. This document describes the architecture, the factors, initial coefficient values, and the reasoning behind each — without prescribing an implementation language.

## Architecture overview

The model is a **multiplicative scoring function** on top of a baseline energy score:

```
final_score = base_energy_score × Π(factor_i)
```

Where each `factor_i` is a multiplier representing one physical effect at the break. This structure is deliberate because:
- Physical effects are approximately independent (wind quality doesn't strongly depend on tide stage in a linear-additive sense)
- A factor of 1.0 means "neutral" — easy to reason about
- Factors > 1.0 are amplifiers; factors < 1.0 are attenuators
- Multiplying handles the case where multiple factors are bad (they compound, which matches reality — bad wind AND bad tide is worse than either alone)

## Inputs

The model takes the following inputs, sourced from data feeds (see file 09):

| Input | Units | Source |
|---|---|---|
| `primary_swell_height` | feet | NDBC 41114 or WW3 forecast |
| `primary_swell_period` | seconds | Same |
| `primary_swell_direction` | degrees (from) | Same |
| `secondary_swell_height` | feet | NDBC 41114 spectral or WW3 |
| `secondary_swell_period` | seconds | Same |
| `secondary_swell_direction` | degrees (from) | Same |
| `wind_speed` | knots | Open-Meteo / NAM / HRRR |
| `wind_direction` | degrees (from) | Same |
| `wind_gust` | knots (optional) | Same |
| `tide_height` | feet (MLLW or MLW — specify) | NOAA CO-OPS |
| `tide_trend` | `rising` / `falling` / `slack` | Derived from tide predictions |
| `minutes_to_next_extreme` | minutes | Derived from tide predictions |
| `bar_state` | categorical | Manual or USACE-derived |
| `forecast_time` | ISO timestamp | — |

Optional/advanced inputs:
- `tertiary_swell_*` — for very mixed seas
- `wind_duration` — hours wind has been blowing in current direction
- `moon_phase` — for spring/neap tide tracking

## The base energy score

**Purpose:** capture the raw wave energy in the water before any break-specific modifications.

**Formula:**
```
primary_energy = primary_swell_height² × primary_swell_period × period_discount(primary_swell_period)
secondary_energy = secondary_swell_height² × secondary_swell_period × period_discount(secondary_swell_period)
total_energy = primary_energy + secondary_energy
base_score = 20 × log10(total_energy / 2 + 1)
```

The `H²T` form approximates wave power per unit crest length (roughly proportional to `(1/8)ρgH²C_g`). The `log10` transform compresses the wide dynamic range of ocean wave energy (spanning 3–4 orders of magnitude) into a usable 0–100 score.

**Period discount function** (reduces the contribution of short-period "wind-chop" swell that doesn't refract cleanly off the jetty):
```
period_discount(p) =
  0.30 if p < 6s
  0.60 if 6 ≤ p < 7s
  0.85 if 7 ≤ p < 8s
  1.00 if p ≥ 8s
```

**Calibration points:**
- Total energy of 10 → base score ~20 (small/marginal)
- Total energy of 50 → base score ~36
- Total energy of 100 → base score ~47
- Total energy of 250 → base score ~64
- Total energy of 500 → base score ~74
- Total energy of 1000 → base score ~83

## Factor 1: Jetty wedge

**Purpose:** reward swell direction near the jetty bearing, where the wedge effect at First Peak is strongest.

**Formula:**
```
jetty_bearing = 90°
delta = |primary_swell_direction - jetty_bearing|  (account for 360° wraparound)
base_factor = 0.75 + 0.45 × exp(-(delta / 30)²)
period_bonus = clamp(0.8 + 0.02 × primary_swell_period, 0.9, 1.15)
jetty_factor = base_factor × period_bonus
```

The Gaussian `exp(-(delta / σ)²)` with σ = 30° falls off smoothly from the optimum. At delta = 0, factor ≈ 1.20. At delta = 30°, factor ≈ 1.04. At delta = 60°, factor ≈ 0.81.

The `period_bonus` captures the fact that long-period swell refracts and wraps more aggressively around the jetty than short-period. At 10s period, bonus = 1.0. At 14s period, bonus ≈ 1.08. At 6s period, bonus ≈ 0.92.

**Calibration notes:**
- σ value (30°) is a guess; the real falloff depends on wavelength and jetty geometry. Could be 25–40°. Calibrate against logged sessions.
- Maximum factor (1.20) may be too high or too low; the observed "juice" on perfect-angle days at First Peak is substantial but hard to quantify without measurement.
- Asymmetry: N-component swells (040°–090°) and S-component swells (090°–130°) may produce different wedge quality. The current model is symmetric; a physics-based SWAN run would produce directional asymmetry.

## Factor 2: Tide stage

**Purpose:** reward high tide, penalize very low or very high tide, add rising tide bonus.

**Formula (piecewise):**
```
if tide_height < 0:         f = 0.40
elif tide_height < 1.5:     f = 0.55 + 0.30 × (tide_height / 1.5)
elif tide_height ≤ 3.0:     f = 0.85 + 0.35 × ((tide_height - 1.5) / 1.5)
elif tide_height ≤ 3.5:     f = 1.20 - 0.10 × (tide_height - 3.0)
else:                       f = 1.15 - 0.15 × (tide_height - 3.5)

if tide_trend == 'rising':
    f *= 1.05
elif tide_trend == 'falling' and tide_height < 1.5:
    f *= 0.92

tide_factor = clamp(f, 0.30, 1.30)
```

**Calibration points:**
- Low tide (0 ft): ~0.55
- Mid-low (1.0 ft): ~0.75
- Mid (2.0 ft): ~0.97
- Mid-high (2.5 ft): ~1.08
- High (3.0 ft): ~1.20
- Rising tide at mid-high: ~1.14 (= 1.08 × 1.05)

**Calibration notes:**
- The "high tide optimal" assumption is the key Fort Pierce-specific element. If the logged sessions don't show a strong high-tide preference, this curve needs revisiting.
- The peak position (2.5–3.0 ft) assumes typical Fort Pierce tide range; should adjust if tidal reference datum is different (e.g., MLLW vs. MLW).

## Factor 3: Wind

**Purpose:** reward offshore wind, penalize onshore, recognize that sub-6kt wind is glass regardless of direction.

**Formula:**
```
offshore_sector = (200° ≤ wind_direction ≤ 340°)
onshore_sector = (30° ≤ wind_direction ≤ 150°)

if wind_speed < 6:
    wind_factor = 1.00
elif wind_speed < 10:
    wind_factor = 1.10 if offshore_sector else (0.85 if onshore_sector else 0.95)
elif wind_speed < 15:
    wind_factor = 1.05 if offshore_sector else (0.65 if onshore_sector else 0.85)
elif wind_speed < 20:
    wind_factor = 0.90 if offshore_sector else (0.40 if onshore_sector else 0.65)
else:
    wind_factor = 0.70 if offshore_sector else (0.20 if onshore_sector else 0.40)
```

**Optional gust penalty** (if gust data available):
```
if wind_gust > 1.8 × wind_speed:
    wind_factor *= 0.90  // gusty conditions are worse than steady
```

**Calibration notes:**
- The 6 kt glass threshold is the most important bug fix relative to commercial forecasts. Empirically verifiable by observing that 3–5 kt onshore winds produce glassy conditions at the break.
- Direction sector boundaries (30° and 150° for "onshore") are based on the coast orientation; exact boundaries could be tuned.
- The nonlinear increase of onshore penalty with speed (0.85 → 0.65 → 0.40 → 0.20) reflects that the damage done by onshore wind to wave quality is not linear.

## Factor 4: Bahama Bank shadow

**Purpose:** attenuate long-period groundswell from south-of-east directions that crosses the shallow bank.

**Formula:**
```
if primary_swell_period < 8:
    shadow_factor = 1.00  // windswell, not shadowed
else:
    if primary_swell_direction < 100:       shadow_factor = 1.00
    elif primary_swell_direction < 120:     shadow_factor = 0.90
    elif primary_swell_direction < 140:     shadow_factor = 0.75
    elif primary_swell_direction < 160:     shadow_factor = 0.60
    else:                                   shadow_factor = 0.40
```

**Calibration notes:**
- The period threshold (8 s) is a simplification. A smoother function would transition from "no shadow" at 6s to "full shadow" at 12s+.
- The direction bins could be smoothed into a continuous function.
- Magnitude of shadow at each bin is estimated from general Atlantic wave propagation literature; empirical calibration at Fort Pierce would refine this.

## Factor 5: Sandbar state

**Purpose:** account for bar quality driven by USACE dredging cycle and storm history.

**Formula:**
```
bar_factors = {
    'post-bypass': 1.15,     // 4-20 weeks after dredge/bypass completion
    'normal': 1.00,          // established bars, default
    'pre-dredge': 0.85,      // worn bars, late in cycle
    'storm-reset': 0.80,     // 1-4 weeks after major storm
    'unknown': 1.00          // no info, assume average
}
bar_factor = bar_factors[bar_state]
```

**Calibration notes:**
- This is a categorical variable; a continuous measure would be better if we had one (e.g., weeks-since-last-dredge with a decay function).
- Magnitude values are guesses based on anecdotal evidence; calibration against logged sessions is essential.
- An `unknown` default of 1.00 means the forecast assumes average bar state; user-supplied bar state is a multiplicative modifier.

## Putting it all together

```
base = compute_base_energy_score(inputs)
jetty = compute_jetty_factor(inputs)
tide = compute_tide_factor(inputs)
wind = compute_wind_factor(inputs)
shadow = compute_shadow_factor(inputs)
bar = compute_bar_factor(inputs)

raw_score = base × jetty × tide × wind × shadow × bar
final_score = clamp(round(raw_score), 0, 100)
```

## Score interpretation / labeling

```
score < 8:     "Flat"            — not worth the drive
score < 20:    "Ankle slappers"   — kids or longboards
score < 35:    "Small but clean"  — fun for a cruise
score < 50:    "Small & fun"      — worth paddling out
score < 65:    "Solid fun"        — quality session
score < 80:    "Pumping"          — drop everything
score < 92:    "Firing"           — session of the month
score ≥ 92:    "Epic"             — session of the year
```

## Comparison to generic models

For validation and reporting, compute a parallel "generic" score approximating what a size-first model would produce:

```
combined_size = max(primary_swell_height, sqrt(primary_swell_height² + secondary_swell_height²))
generic = min(100, combined_size × 12)
if (wind_speed ≥ 4 and onshore_sector):
    generic *= 0.55
if (wind_speed ≥ 10 and onshore_sector):
    generic *= 0.60
```

This gives a baseline to compare against. A key product of this project is showing **when the break-specific model and generic model disagree** — that's where local knowledge beats generic algorithms.

## Reasoning generation

For each forecast, the model should also produce a **text explanation** of why the score came out as it did. This is critical for user trust and for debugging when the score seems wrong.

Structure: inspect each factor's deviation from 1.0 and emit a narrative sentence for each significant contribution:

- If jetty factor > 1.15: "primary swell at X° is near the jetty's sweet spot"
- If tide factor > 1.15: "tide is in the high-water sweet spot"
- If wind_speed < 6: "wind under 6kts is effectively glass"
- If shadow factor < 0.8: "Bahama Bank is shadowing this direction"
- If bar factor > 1.1: "sandbars freshly fed by recent USACE bypass"
- (etc.)

Assemble into a short paragraph. This makes the forecast auditable.

## Forecast time series

A useful product is not just "the current score" but a **time series of hourly scores** across the forecast horizon (typically 7 days). This lets users identify when the good windows are — e.g., "Saturday 7–9 AM is the peak window, scoring 68; Sunday falls off to low 40s due to increasing onshore wind."

Implementation: run the scoring function at each hourly forecast step with wind/tide/swell interpolated to that hour.

## What this model doesn't do (yet)

- **No SWAN nearshore resolution.** The jetty factor is a hand-tuned proxy for what a real SWAN run over BlueTopo bathymetry would compute.
- **No wave-wave interference modeling.** Multi-swell combinations are treated additively in energy rather than with phase/interference.
- **No crowd factor.** Quality ≠ enjoyment, but crowd dynamics aren't in the model.
- **No shark advisory or other safety flags.** Separate concern.
- **No asymmetric jetty response.** The jetty factor is symmetric around 090°, but in reality the geometry is likely asymmetric.

## Cross-references

- Physics behind each factor: [03-swell-physics.md](./03-swell-physics.md), [04-wind-effects.md](./04-wind-effects.md), [05-tide-effects.md](./05-tide-effects.md)
- How to calibrate the coefficients: [11-calibration.md](./11-calibration.md)
- Data sources for each input: [09-data-sources.md](./09-data-sources.md)
