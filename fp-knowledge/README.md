# Fort Pierce Inlet State Park — Surf Forecast Knowledge Base

A comprehensive reference for building a location-specific surf forecast for the **North Jetty at Fort Pierce Inlet State Park** (27.4792° N, 80.2878° W), Treasure Coast, Florida.

The goal is a forecast that beats generic commercial forecasts (Surfline, Magicseaweed, Surf-Forecast) at this specific break by encoding the physics of *this* jetty, *this* inlet, *this* sandbar system, and *this* position on the coast relative to the Bahamas. Generic forecasts miss this spot consistently because they apply coast-wide coefficients that don't match Fort Pierce's actual behavior.

## Reading order

Documents are numbered in the order someone new to the project should read them.

| # | File | What it covers |
|---|---|---|
| 01 | [break-geography.md](./01-break-geography.md) | The physical break — jetty, peaks, inlet, surrounding geography, park access |
| 02 | [bathymetry.md](./02-bathymetry.md) | Ocean floor structure, continental shelf, inlet channel, tidal shoals |
| 03 | [swell-physics.md](./03-swell-physics.md) | How swell interacts with the break — refraction, shoaling, the jetty wedge, the Bahama shadow |
| 04 | [wind-effects.md](./04-wind-effects.md) | Wind thresholds, direction sectors relative to the jetty, sea breeze patterns |
| 05 | [tide-effects.md](./05-tide-effects.md) | Why Fort Pierce prefers high tide, rip current formation, inlet currents |
| 06 | [sandbars-and-dredging.md](./06-sandbars-and-dredging.md) | Dynamic nearshore — USACE dredging cycle, longshore transport, bar migration |
| 07 | [swell-sources.md](./07-swell-sources.md) | Where Fort Pierce's waves come from — hurricanes, cold fronts, nor'easters, trade winds |
| 08 | [seasonal-patterns.md](./08-seasonal-patterns.md) | Month-by-month expected conditions |
| 09 | [data-sources.md](./09-data-sources.md) | Every buoy, model, API, and data feed relevant to this forecast |
| 10 | [forecast-model.md](./10-forecast-model.md) | The scoring model — every factor, coefficient, and its physical justification |
| 11 | [calibration.md](./11-calibration.md) | Methodology for tuning coefficients against real logged sessions |
| 12 | [local-knowledge.md](./12-local-knowledge.md) | Things not in any model — crowds, park hours, sharks, alternate spots |
| 13 | [ml-and-computer-vision.md](./13-ml-and-computer-vision.md) | Computer vision on the webcam, ML rating models, the three-way human-physics-CV feedback loop |

Additional:
- [CLAUDE.md](./CLAUDE.md) — context file for Claude Code sessions. Auto-loads when Claude Code opens this directory.

## Core thesis

Generic commercial forecasts compute something like `score = f(size) × f(period) − wind_penalty + tide_bonus` with coast-wide coefficients. That misses:

1. The **jetty is a reflective/refractive structure** that amplifies specific swell directions (~090° ± 30°) — not a smooth beach.
2. **Fort Pierce prefers high tide**, which is unusual for Florida and contradicts the generic tide offset.
3. The **6-kt wind threshold** — below it, direction is irrelevant. Generic models apply onshore penalties to 5-kt NE winds that are physically glass.
4. The **Bahama Bank shadow** attenuates long-period swell from south of ~100°. Generic models tuned for Palm Beach apply this wrong at Fort Pierce's latitude.
5. The **sandbars are dredge-cycle-dependent**. Generic models have no concept of this. Post-bypass, the banks are better.

## What this knowledge base is not

- Not a forecast itself. It's the reference material a forecast can be built from.
- Not code. Implementation choices should be made after reading this material and planning with Claude Code.
- Not navigational information. Not to be used for boating.

## Scope note

The markdown assumes "Fort Pierce Inlet State Park" means **North Jetty** specifically — the four peaks (First, Second, Third, OK Signs) on the north side of the inlet accessible through the state park. The south side is a different break (and is barely ever surfed). Unless otherwise noted, "the break" means the north side peaks.
