# CLAUDE.md — Context for Claude Code sessions

This file auto-loads when Claude Code starts in this directory. It's here to save you 10 minutes of skimming every session. Read this first.

## What this project is

A location-specific surf forecast for **Fort Pierce Inlet State Park — North Jetty** (27.4792° N, 80.2878° W), Florida. The goal is to beat generic commercial forecasts (Surfline, Magicseaweed, Surf-Forecast) at this specific break by encoding the physics of *this* location.

The user lives in Sebastian, FL — the next inlet north. They have local knowledge and log real sessions. They've noticed Surfline consistently rating conditions "POOR" when the break is actually fun. The goal is a forecast that matches their observations.

## What's in this directory

13 markdown knowledge files, numbered in suggested reading order. **Skim [README.md](./README.md) first** — it has the full index and the core thesis.

- `01-break-geography.md` — physical description of the break
- `02-bathymetry.md` — ocean floor features and data sources
- `03-swell-physics.md` — how swell interacts with this specific break (jetty wedge, Bahama shadow)
- `04-wind-effects.md` — wind thresholds and direction sectors, including the 6kt glass threshold
- `05-tide-effects.md` — why Fort Pierce is counterintuitively a high-tide break
- `06-sandbars-and-dredging.md` — USACE dredging cycle and its effect on bars
- `07-swell-sources.md` — the six meteorological patterns that produce waves here
- `08-seasonal-patterns.md` — month-by-month expectations
- `09-data-sources.md` — every API, buoy, and data feed relevant (tiered by priority)
- `10-forecast-model.md` — the scoring model architecture, factors, initial coefficients
- `11-calibration.md` — how to improve the model with logged session data
- `12-local-knowledge.md` — crowds, access, safety, alternates
- `13-ml-and-computer-vision.md` — computer vision on the webcam, ML rating models, human-in-the-loop feedback; also where "RL" fits (mostly doesn't, but does for bandits)

## The core thesis (why generic forecasts fail here)

1. **The jetty is a reflective/refractive structure** — it amplifies specific swell directions near 090°. Generic forecasts treat Fort Pierce as a smooth beach break.
2. **Fort Pierce prefers HIGH tide**, unusual for Florida. Generic forecasts apply a coast-wide mid-tide preference.
3. **Wind below 6 kts is glass regardless of direction.** Generic forecasts apply onshore penalties to 4–5 kt breezes, producing false "POOR" ratings on actual glass mornings.
4. **The Bahama Bank shadows SE/ESE swell at long periods.** Different attenuation at this latitude than at Palm Beach.
5. **Sandbars are driven by USACE dredging cycle.** Post-bypass bars are materially better; no generic model tracks this.

## What's hand-tuned vs. validated

**Validated (high confidence):**
- Jetty orientation (090°) and geometry — from NOAA Chart 11475
- NDBC buoy positions and data types
- NOAA CO-OPS tide station IDs
- General Florida east coast seasonal patterns
- Bahama Bank physical dimensions and location
- USACE Jacksonville District's role in channel maintenance

**Hand-tuned guesses (need calibration against real sessions):**
- All factor coefficient magnitudes in `10-forecast-model.md`
- Jetty Gaussian σ (30° is a guess; could be 25–40°)
- Tide curve exact peak position (2.5–3.0 ft is plausible, not measured)
- Bar state factor magnitudes (1.15 post-bypass, 0.85 pre-dredge are guesses)
- The 6-kt wind threshold is physics-informed but the exact value could be 5 or 7
- Bahama shadow attenuation magnitudes per direction band

## Priority build order (if you're implementing)

1. **Data ingestion first** — NDBC 41114, NOAA CO-OPS 8722212, Open-Meteo API. Persist observations to a local DB so calibration data starts accumulating immediately.
2. **Scoring model** — straight from `10-forecast-model.md`. Implement as a pure function that takes inputs and returns a score + factor breakdown.
3. **Time series forecast** — run the scorer at each hourly forecast step, output a 7-day hourly score.
4. **Session logging** — the user rates the actual session 0–100; store alongside the forecast inputs for that session time. This is the calibration data.
5. **Calibration analysis** — once enough sessions are logged, compute mean bias, factor-wise bias, regression residuals. See `11-calibration.md`.
6. **Automation** — USACE project page scraping for bar-state, Sentinel-2 tracking for sandbar visual confirmation.
7. **Computer vision / ML** (optional, post-foundation) — webcam CV pipeline per `13-ml-and-computer-vision.md`. Only pursue after steps 1–5 are solid; the three-way human-physics-CV feedback loop is the eventual "good" state of the system.

## Things to not do (unless the user asks)

- **Don't jump to SWAN / SWASH / XBeach.** Yes, a proper physics-based nearshore wave model would be more accurate than the hand-tuned factors. No, it's not worth the implementation cost for a personal forecast tool. Start with the factor model; go physics-based only if calibration data shows the factor model is fundamentally limited.
- **Don't add ML until the physical model is calibrated.** The physical model is interpretable and debuggable; an ML model trained on <200 sessions will just memorize noise.
- **Don't reach for RL.** Most of what people call "RL" in a forecast context is actually supervised learning with active labeling. RL is only the right tool for the notification and peak-recommendation bandits in file 13 — everything else is regression.
- **Don't conflate "current conditions" with "forecast."** The architecture should clearly distinguish "what is happening right now" (observations) from "what will happen in N hours" (model predictions). These have different accuracy profiles and different user presentations.
- **Don't trust commercial forecasts as ground truth.** Surfline is explicitly the thing we're trying to beat; don't use it as a training target.

## What good looks like

A daily forecast that:
- Takes 5 seconds to check (web or mobile)
- Shows a 7-day hourly score with the factors broken out
- Highlights the best windows ("Saturday 7–9 AM, score 68 — light NW offshore, rising tide, 4 ft E at 11s")
- Shows a "generic baseline" score alongside for comparison, so the user can see when local knowledge diverges from commercial forecast
- Lets the user log a session and rate actual conditions in < 30 seconds
- Periodically surfaces calibration insights ("you've rated 15 sessions — current mean bias is +4 (model over-scoring by 4 points), mostly on E swells")

## Meta: how to work with this user

- Dense, specific, factual answers preferred over hedged ones
- Physical reasoning is valued — "because the jetty reflects at this period..." is better than "empirically at this break..."
- They want to understand the *why*, not just the *what*
- They're comfortable with probabilistic / uncertain answers as long as the uncertainty is named
- They don't want filler, caveats, or "let me know if you want more"
- They'll push back if something seems wrong — that's useful signal, not friction

## If the model is wrong

When calibration data shows the model is wrong, the response sequence is:
1. First, check if the inputs are wrong (stale data, wrong tide datum, etc.). Inputs > model.
2. If inputs are fine, check factor magnitudes. Usually one factor is responsible for most of the error.
3. If adjusting a single factor doesn't fix it, look for missing factors (a physical effect the model isn't capturing).
4. Last resort: rethink the architecture.

## Contact with reality

The user's local webcam for ground truth: https://visitstlucie.com/fort-pierce-inlet-webcam-surf/

This should be referenced in development as the easiest way to sanity-check "does the forecast match what's actually breaking right now."
