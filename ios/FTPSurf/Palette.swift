// Palette — the Coastal Horizon tokens mirrored from internal/web/templates/base.html.
// Keep in sync with the web's Tailwind config; both sides share the same hex values.

import SwiftUI

enum Palette {
    static let surface            = Color(hex: 0xfaf9f5)
    static let surfaceBright      = Color(hex: 0xfffefa)
    static let surfaceLow         = Color(hex: 0xf3f4ef)
    static let surfaceContainer   = Color(hex: 0xe9ecdf)
    static let surfaceHigh        = Color(hex: 0xe5e9e2)
    static let surfaceHighest     = Color(hex: 0xdfe4d8)
    static let surfaceLowest      = Color(hex: 0xffffff)

    static let primary            = Color(hex: 0x4c616c)
    static let primaryDim         = Color(hex: 0x40555f)
    static let primaryContainer   = Color(hex: 0xcfe6f2)
    static let onPrimary          = Color(hex: 0xffffff)
    static let onPrimaryContainer = Color(hex: 0x06141b)

    static let secondary          = Color(hex: 0x4f626b)
    static let secondaryContainer = Color(hex: 0xd3e6f0)

    static let tertiary           = Color(hex: 0x74574e)
    static let tertiaryContainer  = Color(hex: 0xfaeeea)

    static let onSurface          = Color(hex: 0x2e342e)
    static let onSurfaceVariant   = Color(hex: 0x42493f)
    static let outlineVariant     = Color(hex: 0xadb4ac)

    static let error              = Color(hex: 0xba1a1a)

    // Hero gradient — matches web's `from-primary via-primary-dim to-secondary`.
    static let heroGradient = LinearGradient(
        colors: [primary, primaryDim, secondary],
        startPoint: .topLeading,
        endPoint: .bottomTrailing
    )

    // Ambient soft shadow — 6% on-surface, mimics web's shadow-ambient-sm.
    static let ambientShadow = Color(red: 46.0/255, green: 52.0/255, blue: 46.0/255).opacity(0.06)
}

// Convenience modifiers for the "layered tone" card pattern.
extension View {
    func coastalCard(radius: CGFloat = 20, padding: CGFloat = 20) -> some View {
        self
            .padding(padding)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(Palette.surfaceLowest)
            .clipShape(RoundedRectangle(cornerRadius: radius))
            .shadow(color: Palette.ambientShadow, radius: 20, x: 0, y: 8)
    }
}
