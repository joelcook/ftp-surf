// ScoreColor mirrors internal/web/web.go's scoreColor — the 0–100 score
// ramp maps into the same color buckets on web and iOS. If you change one,
// change the other.

import SwiftUI
import UIKit

enum ScoreColor {
    static func color(for score: Int) -> Color {
        switch score {
        case ..<8:   return Color(UIColor.systemGray4)
        case ..<20:  return Color(UIColor.systemGray3)
        case ..<35:  return Color(hex: 0x7dd3fc)  // sky-300
        case ..<50:  return Color(hex: 0x67e8f9)  // cyan-300
        case ..<65:  return Color(hex: 0x34d399)  // emerald-400
        case ..<80:  return Color(hex: 0x10b981)  // emerald-500
        case ..<92:  return Color(hex: 0xf59e0b)  // amber-500
        default:     return Color(hex: 0xe11d48)  // rose-600
        }
    }

    static func textColor(for score: Int) -> Color {
        switch score {
        case ..<50:  return Color(UIColor.label)
        default:     return .white
        }
    }

    static func factorTone(_ f: Double) -> Color {
        if f >= 1.05 { return Color(hex: 0x059669) }
        if f <= 0.85 { return Color(hex: 0xe11d48) }
        return Color(UIColor.secondaryLabel)
    }
}

// LightningChip — mirror of internal/web's lightningColor palette. Amber for
// watch (advisory), rose for warning (imminent).
enum LightningChip {
    static func background(_ risk: String) -> Color {
        switch risk {
        case "warning": return Color(hex: 0xffe4e6)  // rose-100
        case "watch":   return Color(hex: 0xfef3c7)  // amber-100
        default:        return Color(UIColor.secondarySystemBackground)
        }
    }

    static func foreground(_ risk: String) -> Color {
        switch risk {
        case "warning": return Color(hex: 0x9f1239)  // rose-800
        case "watch":   return Color(hex: 0x92400e)  // amber-800
        default:        return Color(UIColor.label)
        }
    }
}

extension Color {
    init(hex: UInt32) {
        let r = Double((hex >> 16) & 0xFF) / 255.0
        let g = Double((hex >> 8) & 0xFF) / 255.0
        let b = Double(hex & 0xFF) / 255.0
        self.init(red: r, green: g, blue: b)
    }
}
