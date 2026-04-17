# 03 · Swell Physics at Fort Pierce

How swell interacts with the specific bathymetry and structures at this break. This is the heart of why Fort Pierce behaves differently than a generic beach break and why a generic forecast misses.

## Swell basics (brief)

Swell is characterized by three numbers:
- **Height (H):** significant wave height, typically in feet or meters. Energy scales as H².
- **Period (T):** time between successive wave crests, in seconds. Longer period = more energy per wave AND longer wavelength = feels bottom sooner.
- **Direction (θ):** the direction the swell is coming FROM, in degrees (compass).

Wavelength in deep water: **L = 1.56 × T²** (meters). So a 10 s swell has a wavelength of 156 m; a 15 s swell is 351 m.

Swell "feels the bottom" when water depth < L/2. This is where refraction, shoaling, and interaction with the coast begin.

Energy in the water scales as approximately **E ∝ H²T**. A small long-period swell carries more energy than the same-height short-period swell.

## The jetty wedge — the defining physics of Fort Pierce

The North Jetty is the single most important physical feature of this break. It's a rubble-mound structure extending ~2,500 ft seaward at bearing 090° (perpendicular to the coast). It interacts with incoming swell in three ways simultaneously:

### 1. Reflection
Waves striking the jetty don't just break — a fraction of their energy reflects back. Rubble-mound jetties are not perfect reflectors (unlike a vertical seawall) but they reflect perhaps 30–50% of incident energy depending on angle and wave steepness. The reflected wave propagates away from the jetty roughly perpendicular to the jetty face.

### 2. Refraction around the tip
The water at the jetty tip is ~15 ft (5m) deep. Swell wrapping around the tip refracts due to the depth change, bending toward the shallower water behind the jetty. Long-period swell refracts more strongly than short-period.

### 3. Constructive interference (the "wedge")
When the incoming swell direction is nearly parallel to the jetty (~090° — i.e., perpendicular to the coast), the reflected wave and the incoming wave combine at specific angles. At First Peak (closest to the jetty), this produces the "wedge" — a wave that is effectively the sum of two waves arriving simultaneously from slightly different directions. The wedge can be:
- Significantly taller than either component alone
- Steeper-faced than a single wave
- More barreling (because the peak is concentrated)
- More directional (peeling left or right depending on which side of the jetty constructive interference dominates)

### Directional response

The wedge effect is strongest when swell direction is close to 090° (perpendicular to the coast). As direction rotates away:
- At exactly 090° (direct east): maximum wedge amplification
- At 060–090° (ENE–E): strong wedge, possibly the best angle (slightly angled swell produces cleaner wrapping right)
- At 090–120° (E–ESE): strong wedge, but south-component swell may start being attenuated by Bahama Bank
- At 045°–060° (NE): reduced wedge; swell hits the jetty face more obliquely; more energy reflects but less combines constructively at the peak zone
- Below ~045° (NNE or more northerly): the jetty starts blocking rather than amplifying; swell passes the break before fully interacting with the jetty
- Above ~135° (SE+): poor angle; reflection runs the wrong way relative to the break zone

**Modeling note:** A first-order approximation is a Gaussian response centered on 090° with sigma around 25–35°. A physics-based model (SWAN) would resolve this more accurately and would likely show a slightly asymmetric curve — the jetty affects northerly swell differently than southerly swell because of how the jetty extends off the coast.

### Period dependence (important, often missed)

Long-period swell refracts more strongly than short-period. At the jetty tip (5 m depth), a 12-second swell's wavelength has contracted substantially from its deep-water value; a 6-second windswell's wavelength is barely affected. This means:
- **Long-period swell wraps more aggressively around the jetty** → more energy reaching peaks further north (Second, Third Peak)
- **Short-period swell passes the jetty more like a beach break** → concentrated at First Peak, weaker refraction-based amplification

A good forecast model should modulate the jetty amplification by period — long-period gets more benefit than short-period at a given direction.

## The Bahama Bank shadow

The Little Bahama Bank and Great Bahama Bank are shallow carbonate shelves sitting SE of Florida. Most of the Great Bahama Bank is in 5–10 m of water, with extensive flats <2 m deep. The bank extends from roughly Bimini (~25° N) down to the Turks and Caicos, a distance of about 700 miles.

**What this does to swell approaching Florida from south-of-east directions:**

1. **Bottom friction dissipation.** Swell crossing shallow water loses energy to friction at the seabed. A 12 s swell in 5 m depth loses energy at a rate that depends on height; over hundreds of miles of shallow bank, this can reduce wave height by 50% or more.

2. **Refraction away from the shallow bank.** Swell entering the shallow bank refracts — bends toward the shallower water. For swell heading NW toward Florida, this means the bank tends to redirect energy along the bank edge (not toward Florida).

3. **Breaking losses.** If the swell is tall enough relative to the bank depth, it'll simply break on the bank and never reach Florida.

**Fort Pierce's position relative to the shadow:**

The Bahamas start attenuating swell at Palm Beach and get progressively worse going south. Fort Pierce (27.5° N) is just far enough north to escape the worst of the shadow. This is why Fort Pierce is considered **the first spot north of the Bahamas that meaningfully receives ESE/SE swells** — it's the first break north of the shadow line where a storm off Puerto Rico or the Bahamas can actually send useful energy.

**Direction-dependent shadow at Fort Pierce:**

| Primary swell direction | Shadow effect |
|---|---|
| 030°–080° (NE through E) | No shadow; full energy |
| 080°–100° (E) | Minimal shadow |
| 100°–120° (ESE) | ~10% attenuation at long periods |
| 120°–140° (SE) | ~25% attenuation at long periods |
| 140°–160° (SSE) | ~40% attenuation at long periods |
| 160°+ (S) | Effectively blocked |

**Period dependence:** the shadow is worst for long-period swell because:
- Longer period = deeper water that still "feels" the bottom = more of the bank is relevant to it
- Longer period swell travels slower (group velocity in shallow water), so spends more time getting attenuated

Short-period windswell (<8 s) from south-of-east is typically local — it's being generated by local or regional winds, not a distant storm, so the Bahamas aren't on its path anyway. The shadow factor should only apply to swell with period ≥ 8 s.

## Multi-swell interference

Most real-world forecasts see multiple swell components simultaneously — a primary swell (usually the largest or most-dominant) and one or more secondaries. How these combine at the break depends on:

### Same-direction swells
Two swells from similar directions add approximately linearly in energy terms. If H1 = 3 ft at 10 s and H2 = 2 ft at 10 s from similar directions, the combined height is approximately √(H1² + H2²) ≈ 3.6 ft at 10 s.

### Crossing swells (different directions)
Different-direction swells produce interference patterns — occasional larger "peak" waves where crests align, troughs where they cancel. This is why you sometimes see "sets" that are much bigger than the average. Crossing swells at Fort Pierce are common in late fall/winter when a groundswell from a distant storm (E or SE) combines with locally-generated windswell (NE).

### Period interaction
Long and short period together: the long-period component tends to dominate what the break feels, because it refracts and shoals more strongly. A weaker long-period swell with a stronger short-period windswell will often produce a break that "looks like" the long-period swell but with some chop/texture from the windswell on top.

### Practical modeling approach
For forecast purposes, treating each swell component independently (computing base energy for each, summing in energy units) and applying direction-specific factors to the dominant component is reasonable. The interference-pattern sets are largely unpredictable at the forecast-model scale and only matter for in-session observations.

## Wave steepness and breaking

The H/L ratio (wave height to wavelength) determines whether and how a wave breaks:

- **H/L > 1/7 (steepness > 0.14):** unstable, waves break in open water
- **H/L < 1/20:** very gentle, waves rarely break far from shore

At Fort Pierce, swell typically arrives with H/L well below the breaking threshold and doesn't break until the depth-induced breaking occurs nearshore. The **depth at breaking is approximately 1.3 × wave height** — a 4 ft wave breaks in about 5 ft of water.

This matters for tide dependence: if the sandbars sit in 4 ft of water at low tide and 7 ft at high tide, a 3 ft swell will break heavily on the bar at low tide (bar depth ≈ breaking depth) and barely interact at high tide. Fort Pierce's preference for high tide (see file 05) suggests the bars are actually fairly deep — breaking happens on the bars only at moderate-to-high tides.

## Swell propagation and advance warning

A swell generated by a storm 1,000 miles offshore doesn't arrive instantly. Group velocity (the speed the swell energy propagates) in deep water is approximately **C_g = 1.56 × T / 2** meters per second, or about **T × 1.5 knots**.

Practical advance notice:

- **15 s groundswell** travels at ~22 kts → covers 500 miles in ~22 hours
- **10 s swell** travels at ~15 kts → covers 500 miles in ~33 hours
- **6 s windswell** travels at ~9 kts → covers 500 miles in ~55 hours

This means if a storm forms 1,500 miles east of Florida and starts generating 15-second swell, Fort Pierce gets that swell about 2.5 days later. Longer-period groundswell arrives first; shorter-period energy from the same storm arrives progressively later (this is called "swell spreading" or "dispersion").

**Forecast implication:** distant buoys (like NDBC 41001, 225 nm SE of Cape Hatteras, or 41002, south of Hatteras) can give 12–24 hours of advance warning of groundswell arriving at Fort Pierce. A good forecast system ingests these buoys as leading indicators.

## Cross-references

- Continental shelf and channel bathymetry: [02-bathymetry.md](./02-bathymetry.md)
- Where specific swells come from seasonally: [07-swell-sources.md](./07-swell-sources.md) and [08-seasonal-patterns.md](./08-seasonal-patterns.md)
- How this all gets encoded into a score: [10-forecast-model.md](./10-forecast-model.md)
