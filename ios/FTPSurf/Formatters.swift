// Formatters collects small display helpers — time, direction, units.
// Kept purely presentation-layer; model types stay Codable-primitive.

import Foundation

enum Fmt {
    static let hour: DateFormatter = {
        let f = DateFormatter()
        f.dateFormat = "ha"      // "3pm"
        f.amSymbol = "a"
        f.pmSymbol = "p"
        return f
    }()

    static let dayHour: DateFormatter = {
        let f = DateFormatter()
        f.dateFormat = "EEE h:mma"  // "Sat 3:00p"
        f.amSymbol = "a"
        f.pmSymbol = "p"
        return f
    }()

    static let day: DateFormatter = {
        let f = DateFormatter()
        f.dateFormat = "EEEE, MMM d"  // "Saturday, Apr 18"
        return f
    }()

    static let short: DateFormatter = {
        let f = DateFormatter()
        f.dateFormat = "M/d h:mma"
        f.amSymbol = "a"
        f.pmSymbol = "p"
        return f
    }()

    static let sessionInput: DateFormatter = {
        let f = DateFormatter()
        f.dateFormat = "yyyy-MM-dd HH:mm"
        return f
    }()

    static func cardinal(_ deg: Double) -> String {
        guard deg.isFinite, deg >= 0 else { return "" }
        let dirs = ["N","NNE","NE","ENE","E","ESE","SE","SSE",
                    "S","SSW","SW","WSW","W","WNW","NW","NNW"]
        let raw = Int((deg / 22.5 + 0.5).rounded(.down))
        let idx = ((raw % 16) + 16) % 16
        return dirs[idx]
    }

    static func oneDP(_ x: Double) -> String { String(format: "%.1f", x) }
    static func zeroDP(_ x: Double) -> String { String(format: "%.0f", x) }
}
