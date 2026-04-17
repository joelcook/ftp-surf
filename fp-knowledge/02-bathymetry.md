# 02 · Bathymetry

The ocean floor structure around Fort Pierce Inlet — what's static, what's dynamic, and what data is available. Bathymetry is the thing that turns generic swell, wind, and tide into the specific wave this break produces.

## The general principle

As a wave propagates from deep water to the shore, it begins to "feel" the bottom when the water depth drops below roughly half its wavelength. From that point onward, three bottom-driven processes shape the wave:

- **Refraction:** wave crests bend toward shallower water. A shallow finger extending offshore focuses wave energy; a deep channel defocuses it.
- **Shoaling:** as depth decreases, waves slow and pile up, growing taller and steeper. The rate of this slowdown — the bottom slope — controls the final wave height and the steepness at breaking.
- **Reflection / diffraction:** around hard structures (the jetty), waves bounce and wrap, creating interference patterns that amplify or cancel energy locally.

For a 10-second swell (wavelength ~156m in deep water), "feeling the bottom" starts around **78m depth**. For a 6-second windswell (wavelength ~56m), it's **28m**. This means long-period groundswell is influenced by bathymetry much further offshore than short-period windswell.

## Continental shelf off Fort Pierce

Florida's Atlantic continental shelf at this latitude is relatively narrow compared to North Carolina or Georgia, but wider than Miami-Dade. Key depths moving offshore from the Fort Pierce Inlet:

| Distance offshore | Approximate depth |
|---|---|
| 0.5 mi | 20–30 ft |
| 1 mi | 40–50 ft |
| 3 mi | 60–80 ft |
| 6 mi (NDBC 41114) | 52 ft (16 m, confirmed) |
| 10 mi | ~200 ft |
| 20 mi | 300–600 ft (shelf edge) |
| 30 mi | >1000 ft (Florida Straits slope) |

The shelf edge off Fort Pierce is within about 20 miles of shore. Beyond that, depth drops rapidly into the Florida Straits / Blake Plateau.

The **Gulf Stream** runs roughly parallel to the coast at 15–30 mi offshore at this latitude. Its axis is typically 20–30 mi east of Fort Pierce. The Gulf Stream itself doesn't directly affect the waves reaching the shore (it's a surface current, not a bathymetric feature), but it influences:
- Storm tracks (warm water fuels tropical development)
- Water temperature and associated marine weather
- Occasionally, meanders that affect local surface conditions

## The Oculina Bank

Of specific regional note: there is a protected deepwater coral reef feature called the **Oculina Banks** on the continental shelf edge east of Fort Pierce, extending from about Fort Pierce to Cape Canaveral. It sits in 70–100 m depth. This is not a surf-relevant bathymetric feature (too deep to influence surface waves meaningfully) but it explains signage and fishing restrictions you'll see referenced on NDBC buoy pages.

## The inlet channel

The federal navigation channel through Fort Pierce Inlet is maintained by USACE Jacksonville District. Key parameters:

- **Authorized depth:** 28 ft MLW in the outer entrance channel, 27 ft in the inner channel (federal project depths; actual maintained depth varies)
- **Channel width:** 400 ft at the entrance, narrowing inside
- **Orientation:** roughly 090° (east) through the jetty pair, then curving to enter the Intracoastal Waterway
- **Cross-section:** dredged to trapezoidal profile, slopes at ~1:3 on the sides

**How this affects surfing:**
1. The channel acts as a deepwater "defocusing" feature — swell energy in the channel defocuses (bends away from deep water), sending more energy to the adjacent shallower sandbars. This is part of why First Peak and the adjacent peaks get extra punch.
2. Strong tidal currents through the channel interact with opposing swell on the ebb, occasionally producing steep, standing-wave-like conditions in the channel mouth itself (not surfable, but visible and affects how waves look approaching).
3. Sand that would otherwise migrate south across the inlet is captured by the channel and trapped updrift (north) by the north jetty — the feedstock for the North Jetty sandbars.

## The ebb-tidal shoal

Outside the inlet, beyond the jetty tips, sand carried out on the ebb tide deposits in an **ebb-tidal shoal** (or "ebb delta"). This is a fan-shaped shallow feature sitting in roughly 8–20 ft of water outside the channel entrance. Its exact shape shifts seasonally but its general position is stable.

The ebb-tidal shoal:
- **Refracts incoming swell** away from the channel center (into the peaks on either side)
- **Attenuates swell in the direct line offshore of the channel** — the middle of the inlet mouth sees smaller, more confused waves than the flanks
- **Is the first bathymetric feature long-period swell encounters** as it approaches the shore
- **Can cause steep, short-period standing waves** when ebb current opposes incoming swell

## The sandbars (dynamic)

The surf-break sandbars — where First, Second, Third Peak, and OK Signs actually break — are a separate dynamic feature. These are NOT static bathymetry. They:
- Rebuild from sand bypassed north by USACE operations (and by natural longshore drift)
- Migrate and reshape with every significant storm
- Have characteristic seasonal patterns (winter storms erode, summer rebuilds)
- Are not mapped in any published bathymetric dataset at useful resolution

See [06-sandbars-and-dredging.md](./06-sandbars-and-dredging.md) for full treatment.

## Data sources for bathymetry

In order of usefulness for forecasting:

### NOAA BlueTopo (primary recommendation)
- **Description:** National Bathymetric Source — a composite, gridded dataset combining the best available multibeam, lidar, and chart survey data
- **Resolution:** variable, typically 4m–16m in coastal zones with dense survey coverage
- **Coverage:** Fort Pierce is included
- **Format:** multilayer GeoTIFF with elevation + uncertainty + source layers
- **Access:** AWS Open Data `s3://noaa-ocs-nationalbathymetry-pds/` (no auth required)
- **Update cadence:** monthly (new surveys added as they're processed)
- **Use:** This is what you want for feeding SWAN or any nearshore wave model

### NOAA NCEI Bathymetric Data Viewer
- **Description:** interactive map to search and download individual bathymetric surveys
- **URL:** https://www.ncei.noaa.gov/maps/bathymetry/
- **Data types:** multibeam, singlebeam, lidar, crowd-sourced
- **Use:** for finding specific historical surveys, comparing vintages

### NOAA Chart 11475 — Fort Pierce Harbor
- **Description:** the nautical chart covering this inlet
- **Scale:** 1:10,000 (fairly detailed for a harbor chart)
- **Content:** soundings in feet at MLW, jetty geometry, channel markers
- **Use:** reference for channel geometry and jetty positions. Not useful as a gridded DEM but great for sanity-checking and understanding the published engineering.
- **Access:** https://charts.noaa.gov/

### USACE Jacksonville District surveys
- **Description:** periodic condition surveys of the federal navigation channel
- **Resolution:** very high (channel-focused, sub-meter in the channel)
- **Coverage:** primarily the channel and immediate flanks; the surf-break sandbars are usually outside the survey footprint
- **Use:** most current picture of the channel itself, and useful for tracking dredging volumes/locations

### FDEP Beach Profile Program
- **Description:** Florida Department of Environmental Protection periodic beach and nearshore profile surveys
- **Resolution:** profile-based (transects) rather than gridded
- **Coverage:** coastal Florida, typically every mile or so of beach
- **Use:** tracks the nearshore profile (inshore of the breaking zone) seasonally — useful for understanding how the sandbar system is evolving

### USGS / NOAA topobathy lidar
- **Description:** airborne lidar surveys that capture both the beach topography and shallow nearshore bathymetry (typically to ~10 m depth)
- **Resolution:** 1–2m horizontal, ~15cm vertical in favorable water clarity
- **Coverage:** Florida has been flown multiple times; most recent comprehensive survey for this stretch was ~2020
- **Access:** NOAA Digital Coast Data Access Viewer
- **Use:** best resolution for the shallow surf zone, but becomes a stale dataset quickly as sandbars migrate

## Resolution requirements for forecasting

To properly model surf at Fort Pierce, bathymetric resolution requirements depend on what you're trying to capture:

| Feature to resolve | Minimum grid resolution |
|---|---|
| Continental shelf propagation | 100–500 m |
| Ebb-tidal shoal refraction | 20–50 m |
| Jetty reflection/wedge | 5–10 m |
| Individual sandbar geometry | 2–5 m |
| Breaking wave morphology | 0.5–1 m |

In practice: BlueTopo's 4–8 m grid is enough for everything except the last two rows. For the sandbar and breaking-wave detail you'd need to collect your own high-resolution survey (cheap via Jetski/small-boat multibeam) and update it seasonally.

## Cross-references

- Jetty physics and how it turns bathymetry into waves: [03-swell-physics.md](./03-swell-physics.md)
- USACE operations and the sandbar life cycle: [06-sandbars-and-dredging.md](./06-sandbars-and-dredging.md)
- Where to pull bathymetric data programmatically: [09-data-sources.md](./09-data-sources.md)
