// Router is a tiny ObservableObject that mediates "go to X" intents between
// different parts of the app. Right now its only job is routing push-tap
// deep-links into the Forecast tab. Kept as an explicit type so the signal
// path is obvious — vs. NotificationCenter, which would be opaque.

import SwiftUI

enum AppTab: Hashable {
    case now
    case forecast
    case sessions
    case calibration
}

@MainActor
final class Router: ObservableObject {
    @Published var selectedTab: AppTab = .now
    @Published var pendingForecastTargetTs: Int64?

    func openForecastHour(targetTs: Int64) {
        selectedTab = .forecast
        pendingForecastTargetTs = targetTs
    }

    func consumePendingTarget() -> Int64? {
        let ts = pendingForecastTargetTs
        pendingForecastTargetTs = nil
        return ts
    }
}
