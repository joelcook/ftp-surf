# 05 · Tide Effects at Fort Pierce

Why Fort Pierce prefers high tide (unusual for Florida), how the inlet's tidal currents affect surf, and how to model tide stage and trend.

## Tide range at Fort Pierce

Fort Pierce has a semi-diurnal tide (two highs and two lows per day, roughly 12.5 hours apart). Mean tidal range is about **2.8 ft** (MLW to MHW). Spring tides can reach 3.5+ ft range; neap tides drop to 2.0 ft or less.

**Relevant tide stations:**
- **NOAA CO-OPS 8722670** — Fort Pierce Inlet Bridge (Intracoastal side) — the closest reference
- **NOAA CO-OPS 8722125** — Fort Pierce, inlet entrance — open-ocean reference (may be subordinate station)
- **NOAA CO-OPS 8722212** — Vero Beach — closest primary tide station for the open coast

The inlet itself has a small tidal phase lag relative to the open coast — high tide inside the inlet is typically about 15–25 minutes later than on the open beach. For surf purposes, use the open-coast reference (Vero Beach works well).

## Why Fort Pierce prefers high tide

This is the single most counterintuitive aspect of the break for surfers from elsewhere. Most Florida beach breaks are best at mid-to-low tide. Fort Pierce is opposite.

**The mechanism:** the nearshore sandbars at First Peak and the adjacent peaks sit relatively deep — likely in 6–8 ft of water at low tide, 9–11 ft at high tide.

When a 3 ft swell encounters a sandbar:
- **Breaking depth is approximately 1.3 × wave height** → 3 ft wave breaks in ~4 ft of water
- If the bar is 6–8 ft deep, the wave doesn't break on the bar at low tide — it breaks further inside
- Inside the bar, the wave has already lost energy to friction and partial shoaling; the resulting break is weaker and more disorganized
- At high tide (bar depth 9–11 ft), the wave also doesn't break on the bar directly — it breaks even further inside, on the inner bar or directly on the beach

Wait — that sounds like it should *reduce* surf quality at high tide, not improve it. So why is high tide actually better?

**The full answer involves the jetty wedge and the channel:**

1. At **low tide**, the channel between the jetties is shallower (still deep, but more of the cross-section is "usable" for waves to propagate). Water flows out faster on the ebb, kicking up short-period standing waves. Rip currents form strongly along the beach as water drains back to the channel. Wave shape is disrupted by cross-currents.

2. At **high tide**, the channel is deeper, tidal currents are slower (water has more cross-section to flow through), rip currents are weaker, and the jetty wedge works more cleanly. More importantly, the additional water depth over the sandbars lets waves shoal and break in cleaner form without friction losses from the partially-exposed bar.

3. Empirically reported in every surf guide for the spot: rip currents at low tide "really hurt the waves' form." This is the observation that drives the preference — not a deep physical mystery, but the combination of rip current interference and tidal current effects.

**Practical curve:**

| Tide height (ft, MLW) | Relative quality |
|---|---|
| -0.5 or lower (extreme low) | 0.40–0.55 — flat or rip-disrupted |
| 0.0–1.0 (low tide) | 0.55–0.75 — marginal |
| 1.0–1.5 (low-to-mid) | 0.75–0.85 — workable |
| 1.5–2.0 (mid) | 0.85–1.00 — good |
| 2.0–2.5 (mid-to-high) | 1.00–1.15 — very good |
| 2.5–3.0 (high) | 1.15–1.20 — sweet spot |
| 3.0+ (extreme high) | 1.10–1.20 — still good, starts to get too deep |
| 3.5+ (king tide) | 0.95–1.10 — may be too deep for any bar interaction |

## Rising vs falling tide

**Rising tide** tends to be better than the same height on falling tide, for three reasons:

1. On a rising tide, water is being pushed toward the beach (flood current). This carries sediment landward and tends to reinforce the sandbars. Waves and sediment are moving in the same direction.

2. Rip currents are weakest on the rising portion of the tide (flood current works against them).

3. The combination of increasing depth + inflowing water creates better-organized wave setup.

**Falling tide** adds a penalty, especially once the tide drops below mid:
- Rip currents strengthen as water drains back toward the channel
- The ebb current through the inlet grows, potentially producing steep standing waves in the channel mouth
- Sand tends to be pulled offshore (not helpful for sandbars)

**Modeling suggestion:** apply a modest bonus (~1.05×) to a given height on rising tide, and a moderate penalty (~0.90×) for falling tide below 1.5 ft MLW.

## Tidal currents at the inlet

The tidal prism through Fort Pierce Inlet is substantial — the Indian River Lagoon behind the inlet drains and fills with every tide cycle. This produces strong currents through the channel:

- **Peak flood:** 2–3 kts into the inlet, typically around 2 hours before high tide
- **Peak ebb:** 2–3 kts out of the inlet, typically around 2 hours after high tide
- **Slack water:** at high and low tide (roughly)

**How this affects surf:**

1. **Ebb current + opposing swell:** when the ebb current is running east against east-moving swell, waves can steepen dramatically at the inlet mouth. This can be visible from the beach as steep whitecapped standing waves outside the inlet. Does not directly affect the north-jetty peaks, but is a visual indicator that strong ebb is running.

2. **Currents at the peaks:** the north-jetty peaks are far enough from the channel that direct channel currents are minimal. However, on the south end of the peaks (closest to the jetty), you can feel a persistent northward longshore drift on flood tide and weaker drift on ebb.

3. **Swimmer/surfer safety at inlet mouth:** the channel current is dangerous for anyone who drifts south toward the inlet mouth. Lifeguards flag swimmers off the south end of the north beach during strong ebb.

## Neap/spring tide cycle

The tide range varies with the moon phase:
- **New moon & full moon:** spring tides, range ~3.5 ft
- **First & last quarter:** neap tides, range ~2.0 ft

**Effect on surf quality:**
- Spring tides produce stronger tidal currents → more rip current effect at low tides
- Spring tide extremes (highest highs and lowest lows) extend the "too deep" and "too shallow" windows
- Neap tides keep the break in the "workable" range more of the time
- **Neap tides are generally better for consistency** at Fort Pierce — less variation in bar depth throughout the day

This is a minor effect compared to the main factors, but worth tracking for long-range planning.

## Tide timing in forecasts

For a useful tide input to the scoring model:

1. **Current height** (ft, referenced to MLW or MLLW — specify which)
2. **Current trend** (rising, falling, or slack — slack is defined as within 30 min of high/low)
3. **Minutes to next high/low** (lets you tell "3 hr into falling tide" from "1 hr into falling tide")
4. **Spring/neap phase** (optional refinement)

Fields 1–3 are all available from the NOAA CO-OPS API (`product=predictions`, `interval=hilo` gives you the highs and lows; `product=water_level` gives you the current height).

## Tide + swell timing

Ideal forecast logic combines tide with the peak-swell window:
- **Best case:** peak swell arrival coincides with mid-to-high rising tide. Sweet spot of both variables.
- **Worst case:** peak swell arrives on mid-to-low falling tide. Energy is there but bar depth and rips disrupt the form.

A forecast model should ideally produce hourly scores across a 3–7 day window, so users can identify the tide + swell + wind sweet spot rather than looking at each separately.

## Cross-references

- Sandbar depth context (which controls tide sensitivity): [06-sandbars-and-dredging.md](./06-sandbars-and-dredging.md)
- Wind during rising tide (sea breeze timing): [04-wind-effects.md](./04-wind-effects.md)
- NOAA CO-OPS API details: [09-data-sources.md](./09-data-sources.md)
