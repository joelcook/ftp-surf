// Session is the wire shape for GET /api/sessions. Mirrors internal/api/sessions.go.

import Foundation

struct Session: Codable, Identifiable, Hashable {
    let id: Int64
    let loggedAt: Date
    let sessionStart: Date
    let sessionEnd: Date?
    let rating: Int
    let peak: String?
    let equipment: String?
    let notes: String?
    let barState: String?
    let forecastScore: Int?
    let genericScore: Int?
    let delta: Int?

    enum CodingKeys: String, CodingKey {
        case id, rating, peak, equipment, notes, delta
        case loggedAt = "logged_at"
        case sessionStart = "session_start"
        case sessionEnd = "session_end"
        case barState = "bar_state"
        case forecastScore = "forecast_score"
        case genericScore = "generic_score"
    }
}

struct SessionsResponse: Codable {
    let sessions: [Session]
}

/// SessionDraft is what we POST to /api/sessions.
struct SessionDraft: Codable {
    let sessionStart: Date
    let sessionEnd: Date?
    let rating: Int
    let peak: String?
    let equipment: String?
    let notes: String?
    let barState: String?
    let peakContext: String?
    let peakPullId: Int64?

    enum CodingKeys: String, CodingKey {
        case rating, peak, equipment, notes
        case sessionStart = "session_start"
        case sessionEnd = "session_end"
        case barState = "bar_state"
        case peakContext = "peak_context"
        case peakPullId = "peak_pull_id"
    }
}

struct SessionCreated: Codable {
    let id: Int64
}

struct ResidualPoint: Codable, Identifiable, Hashable {
    let ts: Date
    let forecast: Int
    let actual: Int

    var id: Double { ts.timeIntervalSince1970 }
}

struct CalibrationResponse: Codable {
    let count: Int
    let meanBias: Double
    let recentResiduals: [ResidualPoint]

    enum CodingKeys: String, CodingKey {
        case count
        case meanBias = "mean_bias"
        case recentResiduals = "recent_residuals"
    }
}

struct PeakArmState: Codable, Identifiable, Hashable {
    let name: String
    let pulls: Int
    let mean: Double
    var id: String { name }
}

struct PeakRecommendation: Codable {
    let recommended: String
    let pullId: Int64
    let context: String
    let armStates: [PeakArmState]

    enum CodingKeys: String, CodingKey {
        case recommended, context
        case pullId = "pull_id"
        case armStates = "arm_states"
    }
}
