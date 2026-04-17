# 06 · Sandbars and Dredging

The dynamic nearshore — the part of Fort Pierce's bathymetry that changes and that no standard forecast model accounts for. Tracking the sandbar state is essentially free forecasting edge: the information is public but aggregation is manual.

## Why this matters

All four peaks at Fort Pierce (First, Second, Third, OK Signs) break on sandbars, not on reef or hard bottom. Sandbar geometry determines:
- Where the wave breaks (which peak is the best today)
- How the wave breaks (barreling vs crumbling)
- How long the ride is (well-formed bar = long ride; poorly formed = closeout)
- Whether the peaks are even there at all (post-storm, bars can be flattened for weeks)

A 4 ft clean groundswell with well-formed bars is an epic day. The same swell with flat, stripped-down bars is a closeout mess.

**This is the single most-neglected variable in commercial forecasts** because it requires local knowledge and isn't in any public model. The flip side: it's also the variable you can gain the most edge on.

## Where the sand comes from

Fort Pierce's sandbar system is fed by two sources:

### 1. Longshore transport (natural)
The prevailing longshore drift along the Florida Atlantic coast is **southward** — driven primarily by waves arriving from the NE quadrant (dominant in winter and fall). Sand moves south along the beach.

When this southward-moving sand reaches the north jetty, it's **blocked**. It accumulates on the updrift (north) side of the jetty — this is visible as the wide beach inside the state park. This accumulated sand is the raw material for the sandbars.

Some sand bypasses the jetty naturally during extreme storms and washes into the inlet/channel.

### 2. USACE sand bypass operations (artificial)
The USACE Jacksonville District maintains the federal navigation channel through Fort Pierce Inlet. Without periodic dredging, the channel would shoal in, trap more sand from the north, and starve the south beach.

USACE's operational pattern:
- **Maintenance dredging of the channel** to remove shoaled material (typically every 2–5 years, schedule varies with need)
- **Sand bypass operation:** dredged channel sand (and sometimes additional material scraped from the updrift beach) is pumped/trucked across the inlet to **replenish the south beach** — partially restoring the natural longshore supply that the jetty interrupts

**The updrift beach (north side, inside the state park) is the sandbar reservoir.** When USACE harvests sand from there for bypass, the bars can flatten or shift; as longshore drift refills the reservoir over weeks-to-months, the bars rebuild.

## The dredging cycle and its surf impact

Based on historical patterns (you'll want to verify current status from USACE Jax District):

### Just before dredging (pre-dredge)
- Longshore transport has been feeding the north beach sand reservoir
- Bars are typically at their largest and most well-formed
- Peaks break with more structure
- **BUT:** the channel is shoaling, the inlet is getting congested — USACE is about to take action
- **Quality: above average for the break**

### During active dredging operations
- Equipment is in the inlet (dredge, scows, pipes)
- No physical access issue to the break itself, but may be visible/loud
- Sand being actively removed from the north beach reservoir
- Some of this sand is being placed south of the inlet (bypass); some may be offshore-disposal
- Bars may thin out as their upstream supply is interrupted
- **Quality: variable — initially unchanged, then declining over weeks**

### Just after dredging
- North beach reservoir has been drawn down significantly
- Bars are thinner, possibly weaker peak structure
- Swell punches through more easily without breaking well on the bars
- **Quality: below average for a few weeks to months**

### Recovery phase (post-bypass, weeks 4+)
- Longshore drift starts refilling the north beach reservoir
- Bars rebuild with fresh, uncompacted sand
- New bar morphology often produces above-average form (fresh sand, sharp angles)
- **Quality: peak quality for this cycle**

**Timeline:** the full cycle plays out over 2–5 years depending on when the next dredging event happens. The post-bypass peak quality window is typically weeks 4–20 after the dredging event completes.

## Storm effects on bars

Sandbars respond dramatically to storms:

- **Large long-period swell (groundswell):** typically moves sand offshore, builds larger bars further out, "scoops out" the inner nearshore. Post-storm, the break can be better (bigger sandbars) but the inner/reform section may be flat for a while.
- **Large short-period windswell:** moves sand onshore, fills in troughs, creates flatter profiles with less bar structure. Post-short-period-storm, peaks can be mushier and less defined.
- **Direct tropical-storm or hurricane pass:** complete remodeling. All bets are off until new structure forms, which can take weeks.

**Seasonal pattern:**
- Winter (storm season, NE swell dominant): bars are at their most active — forming, eroding, reforming as waves come in series
- Summer (small wave season): bars are more stable but may flatten overall due to gentle shoreward transport
- Fall (tropical season): bars can be rebuilt or destroyed in a single hurricane pass; most dynamic period

## Peak-by-peak bar analysis

Each of the four peaks has its own characteristic bar:

### First Peak bar
- Closest to the jetty — gets the most sand deposited against the jetty structure
- Typically the largest and most structured bar at the break
- Bar morphology: often an elongated, shore-parallel bar extending from just off the jetty outward
- Most sensitive to jetty-area dredging operations

### Second Peak bar
- ~100 yards north of First Peak
- Smaller bar, more open to direct swell approach
- Characteristic form: more rounded/shore-perpendicular bar
- Works well when First Peak is oversized

### Third Peak bar
- Further north
- Typically the least-developed bar
- Rebuilds slowly post-storm
- Often the last peak to "come back" after a bar-stripping event

### OK Signs bar
- Northernmost
- Most distant from jetty sand supply
- Smallest and most variable bar
- On a typical "everything's working" day, OK Signs is the most crowd-free option

## How to track bar state

**There is no single authoritative source for bar state.** You have to aggregate:

### Public sources
1. **USACE Jacksonville District project page:** `https://www.saj.usace.army.mil/Missions/Civil-Works/Navigation/`
   - Look for "Fort Pierce Harbor" or "Fort Pierce Inlet" project updates
   - Announcements of upcoming dredging cycles
   - Sometimes includes completion dates and volumes

2. **Public notices and bid documents:** USACE publishes contract solicitations when they're planning dredging. These give 3–6 month advance notice.

3. **Florida Department of Environmental Protection beach surveys:** periodic profile surveys of St. Lucie County beaches — the nearshore profile is publicly available. Not frequent enough for real-time tracking but useful for seasonal trend.

### Direct observation (most reliable)
1. **Webcam inspection:** the Visit St. Lucie webcam overlooking Fort Pierce Inlet State Park gives you visual ground truth. Watch over time; you'll learn to read the bars from visual wave break patterns.
2. **In-person visits:** at low tide the bars are partially visible from the beach or (best) from the jetty looking north.
3. **Post-session logging:** every session logged with perceived bar quality builds a time series you can cross-reference against other factors.

### Satellite / aerial
- **Sentinel-2 / Landsat imagery:** free, ~10 m resolution, weekly-ish revisit. In clear water, sandbars are visible as lighter-colored bands perpendicular to shore. Good for detecting major bar reorganizations.
- **NAIP imagery (2-year cadence):** higher resolution but much less frequent; best for annual baseline mapping.
- **Commercial satellite (Planet, Maxar):** daily, sub-meter. Paid.

### Local surf shop chatter
The local surf shops (Gravity Surf, Vero Surf, etc.) post about bar conditions informally. This isn't a machine-readable source but is useful context.

## Forecast modeling treatment

Given the data quality available, treat bar state as a **categorical variable** with discrete levels:

| Level | Description | Typical Duration | Multiplier suggestion |
|---|---|---|---|
| `post-bypass` | Fresh bars, 4–16 weeks after completion of dredge bypass | Weeks 4–20 post-dredge | 1.10–1.20 |
| `normal` | Average conditions, established bars | Most of the cycle | 1.00 |
| `pre-dredge` | Bars thin/worn, approaching dredging need | 6–12 months before next dredge | 0.85–0.95 |
| `storm-reset` | Just after major storm; bar structure destroyed/remaking | 1–4 weeks post major storm | 0.70–0.90 (building back) |
| `unknown` | No information available | Default | 1.00 |

The user should be able to manually set this when they have information; default to `normal` when unknown.

## Future automation

Eventually, bar state could be partially automated:
- **USACE news scraper:** parse project pages for dredging completion dates, auto-transition to `post-bypass` for 4 months
- **Sentinel-2 automated classification:** machine vision over time-series satellite imagery to detect bar position and extent
- **Community tagging:** if multiple logged sessions report significantly below-prediction quality with similar conditions, infer possible bar deterioration

For a first-pass forecast, manual classification with a state variable is sufficient.

## Cross-references

- Why sandbar depth matters for tide preference: [05-tide-effects.md](./05-tide-effects.md)
- The channel itself and how it's maintained: [02-bathymetry.md](./02-bathymetry.md)
- Seasonal timing of storm-driven bar changes: [08-seasonal-patterns.md](./08-seasonal-patterns.md)
- USACE data source endpoints: [09-data-sources.md](./09-data-sources.md)
