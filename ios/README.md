# FTPSurf iOS app

Native SwiftUI app for FTP-Surf. Four tabs — Now, 7-Day, Sessions, Calibration
— all rendered locally from a JSON API. First paint from the cached last-known
response on cold launch; a background refresh updates state behind a subtle
indicator. Push taps deep-link into a specific forecast hour.

**Why native (not a WKWebView wrapper):** the whole point of this app is
"5 seconds to check." A webview round-trip to `ftp-surf.fly.dev` is 300–1500ms
before anything paints. Native SwiftUI with a cached JSON response is under
100ms.

## Files

### App shell
- `FTPSurfApp.swift` — `@main` entry; wires `AppDelegate`, `ForecastStore`,
  `SessionsStore`, `Router` as environment objects.
- `AppDelegate.swift` — UIKit bridge for APNs callbacks.
- `PushManager.swift` — permission, token submission to `/push/register`,
  tap-through routing into the UI via `Router`.
- `Router.swift` — tiny ObservableObject for tab selection and push deep-link
  intents.

### Models (Codable; mirrors `internal/api/types.go`)
- `Hour.swift` — `Hour`, `Window`, `SourceHealth`, `BarStateInfo`,
  `NowResponse`, `ForecastResponse`.
- `Session.swift` — `Session`, `SessionDraft`, `CalibrationResponse`,
  `ResidualPoint`, `PeakRecommendation`, `PeakArmState`.

### Networking
- `APIClient.swift` — URLSession wrapper with ISO8601 Codable + base URL from
  `FTPSurfBaseURL` Info.plist key.

### Stores (ObservableObject; persist last-known to Documents)
- `ForecastStore.swift` — `now` + `series`; `refresh()` hits `/api/now` +
  `/api/forecast`; cached to `now.json` + `forecast.json`.
- `SessionsStore.swift` — recent sessions + calibration; pending POSTs
  queued to `sessions_pending.json` on network failure, replayed on next
  `refresh()`.

### Views
- `RootView.swift` — `TabView` bound to `Router.selectedTab`.
- `NowView.swift` — score card, factor tiles, bar chip, best-windows, source
  health.
- `ForecastView.swift` — day-grouped hourly list; handles push deep-link
  scroll-to-hour.
- `HourDetailView.swift` — factor breakdown; reachable from any hour row.
- `SessionsView.swift` — recent list + "Log" toolbar button.
- `LogSessionView.swift` — sheet-form; fetches peak recommendation on open.
- `CalibrationView.swift` — mean bias + residuals scatter (Swift Charts).

### Support
- `ScoreColor.swift` — score→color ramp (keep in sync with web's
  `scoreColor` in `internal/web/web.go`).
- `Formatters.swift` — date/direction display helpers.
- `Palette.swift` — Coastal Horizon tokens (sand/seafoam/slate, hero
  gradient, ambient shadow). Mirrors `internal/web/templates/base.html`.
- `StarRating.swift` — 0-100 → 0-5 star mapping + `StarRow` view; buckets
  match `starsOf` in `internal/web/web.go`.
- `ExpertToggle.swift` — toolbar pill flipping `@AppStorage("fp-expert")`.
  Raw 0-100 scores and factor breakdowns stay hidden until this is on, so
  first-time visitors see only stars + human labels.

### Resources
- `Info.plist` — standard plist. `FTPSurfBaseURL` key is read at runtime by
  `APIClient`.
- `FTPSurf.entitlements` — `aps-environment = development`; change to
  `production` for an App Store build.

## Creating the Xcode project

Nothing here is checked into an `.xcodeproj` yet — creating one requires
Xcode on the host. Steps:

1. Open Xcode → File → New → Project → iOS → App.
2. Product Name: `FTPSurf`. Interface: SwiftUI. Language: Swift. Minimum
   deployment: **iOS 16.4**.
3. Bundle Identifier: `com.joeltcook93.ftpsurf` (or whatever matches the App
   ID you created in the Apple Developer portal).
4. Delete the generated `ContentView.swift`, `FTPSurfApp.swift`, and
   `Info.plist`. Keep `Assets.xcassets`.
5. Drag the `ios/FTPSurf/*.swift`, `Info.plist`, and `FTPSurf.entitlements`
   files into the project with "Copy items if needed" **unchecked** so the
   Xcode project references this source tree.
6. Target → Signing & Capabilities → enable **Push Notifications**. Confirm
   the entitlements file is linked.
7. Target → Signing & Capabilities → set your Team (requires Apple Developer
   Program membership — $99/yr).

## APNs prerequisites (Apple Developer portal)

Before a real push will deliver, do all of these once:

1. Create an **App ID** at developer.apple.com → Certificates, Identifiers &
   Profiles. Bundle ID = `com.joeltcook93.ftpsurf`. Enable the Push
   Notifications capability.
2. Create an **APNs Auth Key** (Keys section → "+"). Download the `.p8`. Note
   the Key ID. **You cannot re-download this file** — store it somewhere
   durable.
3. Note your **Team ID** (top-right of developer.apple.com, or Account →
   Membership).
4. On the server, pass the four values:
   ```
   -apns-team-id <TeamID> \
   -apns-key-id  <KeyID>  \
   -apns-key-path /path/to/AuthKey_<KeyID>.p8 \
   -apns-bundle-id com.joeltcook93.ftpsurf \
   -apns-env sandbox
   ```

## Testing end-to-end

### Dev (sandbox) — requires a real iPhone

1. Run the server locally with APNs flags, exposed via ngrok (APNs requires
   real HTTPS on the server URL too).
2. Set `FTPSurfBaseURL` in `Info.plist` to the ngrok origin.
3. `xcrun` install the app on a real iPhone (the simulator doesn't receive
   APNs).
4. First launch → iOS permission prompt → tap Allow.
5. `sqlite3 dev.db 'SELECT * FROM push_devices'` should show a row.
6. `curl http://localhost:8080/push/test` → phone should buzz.
7. `go run ./cmd/server -push-now ...` exercises the full bandit path.

### Production (App Store / TestFlight)

- Change `FTPSurf.entitlements` → `aps-environment` to `production`.
- Change server flag `-apns-env production`.
- The same `.p8` works for both environments; only the entitlement and
  server flag differ.

## Architectural notes

**Single source of truth.** Scoring, bandits, and all model-dependent logic
live in Go (`internal/scoring`, `internal/forecast`, `internal/bandit`). The
Swift side only renders what the API sends. The factor breakdown, label
bands, and score color ramp are the narrow edges where the web UI (Go
templates) and iOS UI (SwiftUI) need to stay aligned — when changing any of
those, update both `internal/web/web.go:scoreColor`/`scoring.Label` and
`ios/FTPSurf/ScoreColor.swift`/the label case handling in SwiftUI views.

**Offline-first.** `ForecastStore.init` reads the last-known response from
Documents and renders immediately; `refresh()` runs behind the scenes. The
same pattern for sessions: cached list renders first, new sessions POST
through a retry queue.

**No third-party dependencies.** `URLSession` + `Codable` + `UserDefaults`
+ `Swift Charts` (Apple, iOS 16+) cover everything. If you find yourself
reaching for SwiftPM packages, there's probably a simpler path.
