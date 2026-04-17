# 12 · Local Knowledge

The things that aren't in any model but matter for a usable forecast: crowds, park access, sharks, alternate spots, local culture. A forecast score tells you if the waves are good; this document tells you whether to actually go.

## Park hours and access

### Standard access
- **Park opens:** 8:00 AM daily
- **Park closes:** sundown
- **Entrance fee:** per-vehicle, few dollars; an annual Florida State Parks pass covers it
- **Pass holder pre-8AM access:** annual pass holders can request a monthly gate combination code for dawn patrol access. The combo changes monthly.

### Why this matters for forecasting
The best wind window at Fort Pierce is frequently **5:30 AM – 9:00 AM** — the dawn-to-mid-morning sweet spot before the sea breeze kicks in. This means the best conditions often occur before public park opening. If you're not an annual pass holder, you're missing the prime window.

**Practical implication for the forecast tool:** when generating hourly forecasts, the scores during the 6–8 AM window should reflect realistic access — perhaps with a flag indicating "requires park pass for this window."

### Getting the annual pass
- **Purchase:** online at `https://www.floridastateparks.org/` or at any Florida State Parks entry station
- **Cost:** ~$60/year for individual, $120 for family (subject to change)
- **ROI:** pays for itself in ~15 park visits. For a regular surfer, this is a no-brainer.
- **Coverage:** gets you into every Florida State Park, including Sebastian Inlet (the other major Treasure Coast spot) and all the non-surf parks

## Crowds

### Baseline crowd expectation
Fort Pierce Inlet is a **crowded break**. Quoting from the Surfline spot guide: "About the only time North Jetty isn't crowded is before 8 a.m. On weekends, after school and during business hours, it's a complete zoo."

### Crowd patterns
- **Dawn (before 8 AM):** light. Annual-pass holders only; mostly locals.
- **8–10 AM weekdays:** moderate. Office workers sneaking in a session, retired locals.
- **10 AM–5 PM weekdays:** moderate to busy, especially during school holidays.
- **After-school (3–6 PM):** heavy — local kids, teachers, early-off-work crowd.
- **Weekends (any time of day):** heavy to zoo.
- **Holiday weekends:** zoo. Consider alternate spots.

### Peak-by-peak crowd distribution
- **First Peak:** always the most crowded. Hierarchical lineup with regulars who hold priority. Respect this.
- **Second Peak:** slightly less crowded but still competitive.
- **Third Peak and OK Signs:** almost always the least crowded options. The "escape" peaks when First is a zoo.

### Crowd-aware forecasting
A good forecast for this specific break might include:
- Peak recommendations ("today is a Second Peak day — First will be a zoo on this NE swell")
- Crowd overlay ("expected crowd: heavy given weekend + 68 score")
- Timing suggestions ("6:30–7:30 AM window before crowd builds")

## Local etiquette

### Surfline's spot guide is blunt about this:
- "Okay, but humility and respect appreciated."
- "The local longboarders will always dominate several of the peaks."
- "Don't hassle anybody in a pickup truck, or you may find yourself looking a shotgun square in its eyes."

Translated: this is a working-class surf town, not a tourist destination. The locals are tough and territorial in a low-key way. Basic etiquette works:
- Don't drop in on locals (or anyone).
- Don't paddle straight to First Peak as an outsider on a crowded day.
- Give respect, get respect.
- If you see someone getting their wave, don't paddle harder to steal it.

## Sharks

### Background
The Treasure Coast sees shark sightings year-round but with seasonal peaks. Fort Pierce Inlet specifically is a **moderate shark-risk spot** — not as intense as New Smyrna Beach further north (worldwide shark-attack leader per capita) but more than you'd see at Miami Beach.

### Peak shark periods
- **Summer months:** warmer water brings more activity, more bait fish close to shore
- **Fall baitfish migration:** September–November, schools of baitfish move through, bringing predators
- **Post-storm periods:** churned water brings sharks closer to shore, reduces visibility

### Species commonly present
- Blacktip sharks (most common, typically small, rarely aggressive)
- Spinner sharks (acrobatic, usually 4–6 ft)
- Lemon sharks (larger, usually non-aggressive)
- Occasional bull sharks (the concerning ones — aggressive, known to attack in murky water)
- Rare but present: tiger sharks, hammerheads

### Practical implications
- **Clear water:** generally safer (sharks and surfers can see each other).
- **Murky water post-storm:** higher risk of mistaken-identity bites.
- **Dawn and dusk:** higher activity.
- **Bait schools visible:** exit the water. Bait ball = predator follow-up.
- **Spotted a shark:** don't panic. Most will investigate and leave. Exit calmly but promptly.

### Shark advisories
- **ISAF (International Shark Attack File):** tracks incidents; Florida data at `https://www.floridamuseum.ufl.edu/shark-attacks/`
- **FWC (Florida Fish & Wildlife):** occasionally issues advisories
- **Local news and Facebook groups:** often the fastest information source for recent sightings

A forecast system could flag "recent shark activity reported in area" if a source is available, but it's mostly ambient context rather than a direct factor.

## Lightning and afternoon storms

**Summer (May–October) Florida afternoon thunderstorms** are a serious safety concern:
- Often form on the sea breeze front in early afternoon
- Develop rapidly — 30 min from clear sky to strike range
- Lightning over water = exit the water immediately
- Florida is the US lightning-strike capital for a reason

A forecast tool should ideally integrate NWS lightning risk. Even a simple "thunderstorm probability > 50% in the next 2 hours" flag is useful.

## Water quality

### Usually fine
Fort Pierce water is typically clear to moderately turbid, blue-green in good weather.

### Occasional issues
- **Post-heavy-rain:** runoff through Taylor Creek and the St. Lucie River carries suspended sediment and possibly agricultural runoff. Water can turn brown.
- **Harmful algal blooms:** occasionally affect the east coast (red tide more common on west coast but does happen here). Check FWC HAB reports.
- **Sargassum:** seasonal seaweed influx, particularly April–July. Doesn't affect surfing but is unpleasant.

## Alternate spots (when Fort Pierce doesn't work)

### Too small at Fort Pierce, try north:
- **Sebastian Inlet** (25 mi north) — most famous Florida break, magnet for swell, different coastline orientation
- **Indialantic / Melbourne Beach** (~60 mi north) — exposed beach breaks
- **Cocoa Beach Pier** (~90 mi north) — longer-boarding friendly, more consistent

### Too big / out of control at Fort Pierce:
- **Hutchinson Island** (just south) — some more protected spots along this stretch
- **Palm Beach** (60 mi south) — gets bigger swells shadowed by the Bahamas, but paradoxically can be more manageable on big south swells

### Wrong wind direction:
- **St. Lucie Inlet** (20 mi south) — another jettied inlet with similar dynamics
- **Jupiter Inlet** (45 mi south) — faces slightly differently

### Want variety:
- **New Smyrna Beach** (~120 mi north) — most consistent break in Florida, but be aware of the shark statistics
- **Jacksonville Beach** (~200 mi north) — different coastal orientation, works on different swells

## Gear considerations

### Typical Fort Pierce wave profile
- **Size:** 2–4 ft most days, 5–8 ft on event peaks
- **Power:** moderate; fatter on the inside, punchy near the jetty wedge
- **Ride length:** short (50–150 ft typical)

### Recommended equipment
- **Shortboard:** 5'10" – 6'4" performance shortboard for typical days
- **Mid-length / groveler:** 6'6" – 7'6" for small days and to catch more waves
- **Longboard:** always productive; many of the peaks are better on a longer board
- **Step-up / gun:** only for rare 6+ ft days (hurricane swell)

### Wetsuit requirements by month
- **Dec–Feb:** full 3/2 mm wetsuit or 4/3 mm on cold mornings
- **Mar, Nov:** 3/2 spring suit
- **Apr, Oct:** board shorts or spring suit
- **May–Sep:** board shorts / bikini

## The forecast-to-action pipeline

A practical use of a good forecast at this break:

1. Check the forecast the night before. Identify the window.
2. If window is before 8 AM and you have a pass, set an alarm.
3. Check the webcam in real time before leaving the house (confirms the forecast is matching reality).
4. Check the tide table for your exact target time.
5. Go. Evaluate on-site; adjust peak selection based on what's actually working.
6. Log the session afterward for calibration data.

## Shops and services near the break

Not exhaustive, but useful to know:

- **Gravity Surf Shop** — local shop, good local knowledge
- **The Rip Tide Surf Shop** — boards, wax, repairs
- **Archie's Seabreeze** — classic post-surf food spot on A1A
- **Little Jim's Bait & Tackle** — fishing but good local source for inlet conditions

## Cross-references

- The physical break: [01-break-geography.md](./01-break-geography.md)
- Timing context for seasonal water temps and afternoon storm patterns: [08-seasonal-patterns.md](./08-seasonal-patterns.md)
- Webcam URL for ground truth: [09-data-sources.md](./09-data-sources.md)
