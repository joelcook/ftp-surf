// Hour mirrors the JSON shape returned by GET /api/now and /api/forecast.
// Field names and types are the contract — keep in sync with internal/api/types.go.

import Foundation

struct Hour: Codable, Identifiable, Hashable {
    let ts: Date
    let computedAt: Date
    let coeffsVersion: String
    let score: Int
    let generic: Int
    let label: String

    let base: Double
    let jetty: Double
    let tide: Double
    let wind: Double
    let shadow: Double
    let bar: Double

    let windKt: Double
    let windDir: Double
    let tideFt: Double
    let swellHFt: Double
    let swellPS: Double
    let swellDirDeg: Double

    let reasoning: [String]?

    // Local-knowledge overlays (derived from ts, mirrored from internal/local).
    let parkAccess: String  // "pass" | "open"

    // NWS lightning overlay (nil when no active alert overlaps this hour).
    let lightningRisk: String?   // "warning" | "watch"
    let lightningEvent: String?  // e.g. "Severe Thunderstorm Warning"

    var id: Int64 { Int64(ts.timeIntervalSince1970) }

    enum CodingKeys: String, CodingKey {
        case ts, score, generic, label, base, jetty, tide, wind, shadow, bar
        case computedAt = "computed_at"
        case coeffsVersion = "coeffs_version"
        case windKt = "wind_kt"
        case windDir = "wind_dir"
        case tideFt = "tide_ft"
        case swellHFt = "swell_h_ft"
        case swellPS = "swell_p_s"
        case swellDirDeg = "swell_dir_deg"
        case reasoning
        case parkAccess = "park_access"
        case lightningRisk = "lightning_risk"
        case lightningEvent = "lightning_event"
    }
}

struct Window: Codable, Hashable, Identifiable {
    let start: Date
    let end: Date
    let hours: Int
    let peak: Int
    let avg: Int

    var id: Double { start.timeIntervalSince1970 }
}

struct BarStateInfo: Codable, Hashable {
    let kind: String
    let source: String
    let observedAt: Date
    let reason: String?

    enum CodingKeys: String, CodingKey {
        case kind, source, reason
        case observedAt = "observed_at"
    }
}

struct SourceHealth: Codable, Hashable, Identifiable {
    let source: String
    let lastOkAt: Date?
    let ageMin: Int
    let fresh: Bool
    let lastError: String?

    var id: String { source }

    enum CodingKeys: String, CodingKey {
        case source, fresh
        case lastOkAt = "last_ok_at"
        case ageMin = "age_min"
        case lastError = "last_error"
    }
}

struct NowResponse: Codable {
    let current: Hour?
    let bestWindows: [Window]
    let health: [SourceHealth]
    let computedAtMinAgo: Int
    let barState: BarStateInfo?
    let hasForecast: Bool

    enum CodingKeys: String, CodingKey {
        case current, health
        case bestWindows = "best_windows"
        case computedAtMinAgo = "computed_at_min_ago"
        case barState = "bar_state"
        case hasForecast = "has_forecast"
    }
}

struct ForecastResponse: Codable {
    let hours: [Hour]
    let computedAt: Date
    let coeffsVersion: String

    enum CodingKeys: String, CodingKey {
        case hours
        case computedAt = "computed_at"
        case coeffsVersion = "coeffs_version"
    }
}
