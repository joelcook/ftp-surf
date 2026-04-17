# 09 · Data Sources

Every external data source relevant to forecasting Fort Pierce Inlet surf. Organized by data type. All are public and most are free.

## Wave / swell observations

### NDBC 41114 — Fort Pierce (primary local buoy)
- **Full name:** "Fort Pierce, FL (134)" / CDIP Station 134
- **Operator:** Scripps Institution of Oceanography (CDIP program, funded via NOAA)
- **Position:** 27.552° N, 80.216° W — approximately 6 nm NE of Fort Pierce Inlet
- **Water depth:** 16 m (52 ft)
- **Sensor type:** Waverider buoy (directional wave measurement)
- **Data available:** significant wave height, dominant period, average period, peak direction, swell & wind-sea decomposition, full spectral data (α1, α2, r1, r2)
- **Update cadence:** hourly (sometimes 30-min)
- **API endpoints:**
  - Latest observations (text): `https://www.ndbc.noaa.gov/data/realtime2/41114.txt`
  - Spectral decomposition: `https://www.ndbc.noaa.gov/data/realtime2/41114.spec`
  - Page: `https://www.ndbc.noaa.gov/station_page.php?station=41114`
  - 45-day tabular: `https://www.ndbc.noaa.gov/station_realtime.php?station=41114`
  - CDIP access (richer data, recommended): `https://cdip.ucsd.edu/m/products/?stn=134`
- **Notes:** This is your primary input. The `.spec` file includes swell vs. wind-sea separation which lets you separate groundswell from local wind-wave contributions.

### NDBC 41113 — Cape Canaveral Nearshore
- **Position:** 28.4° N, 80.533° W — approximately 3 nm east of Cape Canaveral
- **Water depth:** ~10 m
- **Use:** backup/comparison to 41114 when needed. Roughly 70 nm north of Fort Pierce, so comparable latitude-band swell exposure.

### NDBC 41009 — Canaveral (offshore)
- **Position:** 28.503° N, 80.185° W — roughly 20 nm ENE of Cape Canaveral
- **Water depth:** ~42 m
- **Use:** intermediate-offshore indicator. Sees swell before 41114 does by a few hours for ENE/E swell.

### NDBC 41010 — Canaveral East
- **Position:** 28.878° N, 78.485° W — ~120 nm east of the Cape
- **Water depth:** 872 m (deepwater)
- **Use:** early warning for ESE/SE swell windows. Typically gives 12–24 hr advance indication of incoming swell relative to the coastline.
- **Reliability note:** this buoy has had significant downtime historically. Verify status before relying on it.

### NDBC 41002 — South Hatteras (distant early warning)
- **Position:** 31.887° N, 74.920° W — ~225 nm south of Cape Hatteras
- **Water depth:** ~3,800 m (deepwater)
- **Use:** primary indicator for NE/ENE groundswell development off the mid-Atlantic. Typically gives ~24 hr advance warning for NE swell reaching Fort Pierce.
- **Notes:** This buoy went adrift in late 2025 — verify current status.

### NDBC 41001 — East Hatteras (distant)
- **Position:** 34.760° N, 72.317° W — ~150 nm east of Cape Hatteras
- **Water depth:** ~4,400 m
- **Use:** storm-genesis detection for hurricanes and nor'easters tracking up the Atlantic coast.

### NDBC 41047 — NE Bahamas
- **Position:** 27.514° N, 71.510° W — deep Atlantic east of Florida
- **Water depth:** ~5,400 m
- **Use:** detect swell from the east — particularly valuable for tropical swells from the Cape Verde latitudes. Reliability has been variable recently.

### CDIP models and forecasts
- **URL:** https://cdip.ucsd.edu/
- **Content:** spectral wave models and nearshore forecasts, including for specific Florida locations
- **Use:** free, better-than-NDBC-alone for forecast outputs rather than just observations

## Wave model forecasts

### NOAA WaveWatch III (WW3)
- **Description:** NOAA's global operational wave model
- **Resolution:** global 0.167° (~18 km); regional 0.067° (~7 km)
- **Forecast horizon:** 180 hr (7.5 days)
- **Access:**
  - NOMADS: `https://nomads.ncep.noaa.gov/pub/data/nccf/com/wave/prod/`
  - THREDDS: `https://polar.ncep.noaa.gov/waves/`
  - Output in GRIB2 format
- **Fields:** significant wave height, primary period, primary direction, wind-sea and swell decomposition
- **Use:** primary model-based swell forecast. Noisy near the coast; better for offshore propagation than nearshore detail.

### NWS NWPS (Nearshore Wave Prediction System)
- **URL:** https://www.weather.gov/mfl/marine — various WFO-specific nearshore wave forecasts
- **For Fort Pierce:** the Melbourne WFO (NWS MLB) provides nearshore wave forecasts covering this stretch
- **Use:** a nearshore refinement of WW3, typically running a higher-resolution nested model

### ECMWF global wave model
- **Description:** European Centre's operational wave model
- **Resolution:** ~14 km globally
- **Access:** raw data requires ECMWF account; accessible via Windy.com free tier or Open-Meteo
- **Use:** often outperforms NOAA WW3, especially for tropical systems. Worth comparing.

## Wind observations and forecasts

### NDBC 41114 (wind observations)
- Same buoy as above — includes wind speed, direction, and gust data
- Real-time only; not forecast

### NOAA NDBC land stations
- Stations at Fort Pierce Inlet (land-based, various) and Vero Beach Airport (VRB/KVRB)
- Real-time wind observations; good for current land-side wind state

### NAM (North American Mesoscale Model)
- **Resolution:** 12 km CONUS
- **Forecast horizon:** 84 hr
- **Access:** NOMADS / NWS APIs
- **Use:** short-range wind forecast, reasonable quality

### HRRR (High-Resolution Rapid Refresh)
- **Resolution:** 3 km CONUS
- **Forecast horizon:** 48 hr
- **Access:** NOMADS, or via Unidata THREDDS
- **Use:** best short-range wind forecast for detailed resolution; good for timing the sea breeze

### GFS (Global Forecast System)
- **Resolution:** 13 km globally
- **Forecast horizon:** 384 hr (16 days)
- **Use:** long-range synoptic outlook

### Open-Meteo API (convenience wrapper)
- **URL:** `https://api.open-meteo.com/v1/forecast`
- **Access:** free, no API key required
- **Models included:** ECMWF, GFS, NAM, HRRR (some combined into ensemble forecasts)
- **Use:** easiest way to get wind forecasts without running models yourself. Sample request:
  ```
  https://api.open-meteo.com/v1/forecast?latitude=27.475&longitude=-80.288&hourly=wind_speed_10m,wind_direction_10m,wind_gusts_10m&forecast_days=16
  ```

## Tide data

### NOAA CO-OPS — Tides and Currents
- **Base URL:** `https://api.tidesandcurrents.noaa.gov/api/prod/datagetter`
- **Relevant stations:**
  - **8722212** — Vero Beach, FL (primary nearby tide station)
  - **8722670** — Fort Pierce Inlet bridge (subordinate station, slight lag)
  - **8722125** — Fort Pierce
- **Products:**
  - Water level: `product=water_level&station=XXX&datum=MLLW&time_zone=lst_ldt&units=english&format=json`
  - Predictions: `product=predictions&station=XXX&date=today&datum=MLLW&time_zone=lst_ldt&units=english&interval=hilo&format=json`
  - Currents (inlet channel): `product=currents&station=XXX` — if station available
- **Use:** authoritative source for tide heights, high/low times, and forecast predictions. Free, no auth.

## Bathymetry data

### NOAA BlueTopo (primary)
- **URL:** `https://nauticalcharts.noaa.gov/data/bluetopo.html`
- **AWS bucket:** `s3://noaa-ocs-nationalbathymetry-pds/`
- **Format:** multi-layer GeoTIFF (elevation, uncertainty, source)
- **Resolution:** variable, typically 4–16 m in coastal areas
- **Update frequency:** monthly
- **Access:** AWS Open Data (no auth required); also viewable via NOAA nowCOAST

### NCEI Bathymetric Data Viewer
- **URL:** `https://www.ncei.noaa.gov/maps/bathymetry/`
- **Content:** search interface for individual multibeam, lidar, and singlebeam surveys
- **Use:** finding specific historical surveys; comparing vintages

### NOAA Chart 11475 — Fort Pierce Harbor
- **URL:** `https://charts.noaa.gov/`
- **Content:** nautical chart with soundings and jetty geometry
- **Use:** human reference, not gridded data

## USACE dredging records

### USACE Jacksonville District — Navigation projects
- **URL:** `https://www.saj.usace.army.mil/Missions/Civil-Works/Navigation/`
- **Content:** project pages for each federal navigation project, including Fort Pierce Harbor. Includes:
  - Current channel conditions
  - Upcoming dredging schedule
  - Completed dredging summaries (sometimes)
- **Access:** public HTML pages; not a structured API
- **Use:** manual check periodically, or build a scraper

### USACE eHydro (condition surveys)
- **URL:** `https://navigation.usace.army.mil/Survey/Hydro`
- **Content:** channel condition survey data from the Corps
- **Use:** authoritative channel bathymetry; technical but current

### USACE SAM (contract solicitations)
- **URL:** `https://sam.gov/` — search for Jacksonville District contracts
- **Content:** advance notice of upcoming dredging contracts (months of lead time)
- **Use:** predictive — see dredging operations before they start

## Weather forecasts and discussion

### NWS Melbourne (MLB) — forecast office covering Fort Pierce
- **URL:** `https://www.weather.gov/mlb`
- **Key products:**
  - Area Forecast Discussion (AFD): plain-text forecaster narrative — essential for pattern context
  - Zone forecast: specific to Treasure Coast zone
  - Marine forecast: offshore conditions
  - Nearshore marine forecast
- **API:** `https://api.weather.gov/points/27.475,-80.288` gives you the forecast endpoints in JSON
- **Use:** critical for narrative pattern context; the forecast discussion often calls out specific swell-producing systems days in advance

### National Hurricane Center (NHC)
- **URL:** `https://www.nhc.noaa.gov/`
- **API/feeds:** RSS and Atom feeds; JSON advisory products
- **Key products:**
  - Tropical Weather Outlook (5-day, 7-day)
  - Active cyclone advisories
  - Forecast tracks and cones
- **Use:** essential during hurricane season. Advance notice for tropical swells.

### NOAA Climate Prediction Center (CPC)
- **URL:** `https://www.cpc.ncep.noaa.gov/`
- **Content:** ENSO status, 6–10 day outlooks, 8–14 day outlooks, monthly and seasonal outlooks
- **Use:** long-range pattern context. Monthly ENSO status update is relevant for Fort Pierce's seasonal surf outlook.

## Satellite and remote-sensing

### Sentinel-2 (ESA)
- **Coverage:** global, ~10 m resolution, ~5-day revisit
- **Access:** free via Copernicus Open Access Hub; also on AWS
- **Use:** visible-light imagery of the inlet/break area. Sandbar visible in clear water. Good for seasonal sandbar tracking.

### Sentinel-6 Michael Freilich & Jason-CS
- **Coverage:** global sea surface height
- **Access:** free via NASA and ESA
- **Use:** detect large-scale storm-driven sea surface changes; validate offshore wave height estimates

### NOAA Ocean Prediction Center — sea state maps
- **URL:** `https://ocean.weather.gov/`
- **Content:** analyzed and forecast sea-state maps for the North Atlantic
- **Use:** visual overview of where big waves are in the ocean; helpful for spotting incoming swell

## Comparison / competitive forecasts

These are useful to **compare against** your forecast, NOT to use as inputs (they're derived from models you're also ingesting):

### Surfline
- **URL:** `https://www.surfline.com/surf-report/fort-pierce-inlet/5842041f4e65fad6a7708aa3`
- **Use:** baseline competitor score. Note their API is gated; scraping blocked.
- **Caveat:** Surfline's algorithm (LOTUS) is the one we're explicitly trying to beat at this break.

### Surf-Forecast.com
- **URL:** `https://www.surf-forecast.com/breaks/Fort-Pierce-North-Jetty`
- **Use:** alternative human-readable forecast. Uses different model chain from Surfline; comparing them identifies model disagreement.

### Magicseaweed (now merged with Surfline but still live in some regions)
- Legacy data; may still have historical archives useful for calibration

### Surf Guru
- **URL:** `https://www.surfguru.com/ft-pierce-inlet-surf-report`
- **Use:** more Florida-specific; includes local buoy display

## Webcam / visual verification

### Visit St. Lucie — Fort Pierce Surf Cam
- **URL:** `https://visitstlucie.com/fort-pierce-inlet-webcam-surf/`
- **Content:** embedded live camera of Fort Pierce Inlet State Park break area
- **Use:** visual ground truth for current conditions; essential for calibrating whether a forecast score matches what's actually breaking.

### Surfline cam (premium)
- Part of Surfline's paid service
- Higher quality, rewind functionality

## Data source priority tiers for a new forecast system

**Tier 1 (build these first):**
1. NDBC 41114 (observations — what the swell actually is right now)
2. NOAA CO-OPS 8722212 (tide predictions and current water level)
3. Open-Meteo API (wind forecast, easy to use)
4. NWS MLB Area Forecast Discussion (pattern context)

**Tier 2 (add these for improved accuracy):**
5. WaveWatch III (forecast swell, not just current)
6. NDBC 41001 and 41002 (advance warning from distant buoys)
7. NOAA BlueTopo (if running nearshore wave model)
8. NHC tropical outlooks (seasonal)

**Tier 3 (nice-to-have, optional):**
9. Sentinel-2 imagery (sandbar tracking)
10. USACE project page scraping (dredge cycle tracking)
11. Surfline / Surf-Forecast for comparison baselines

## Cross-references

- How to combine these sources into a forecast model: [10-forecast-model.md](./10-forecast-model.md)
- Calibrating against observations: [11-calibration.md](./11-calibration.md)
