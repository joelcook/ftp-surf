// ExpertToggle is a small pill in the top-right of each screen that flips
// the `fp-expert` AppStorage flag. Mirrors the web's Alpine store('ui').
// When off: casual view (stars + labels). When on: raw 0-100 scores and
// breakdowns come out of hiding.

import SwiftUI

struct ExpertToggleButton: View {
    @AppStorage("fp-expert") var expert: Bool = false

    var body: some View {
        Button {
            expert.toggle()
        } label: {
            HStack(spacing: 4) {
                Image(systemName: expert ? "binoculars.fill" : "binoculars")
                    .font(.system(size: 11, weight: .semibold))
                Text(expert ? "Expert" : "Simple")
                    .font(.system(size: 11, weight: .semibold))
                    .textCase(.uppercase)
                    .kerning(0.5)
            }
            .padding(.horizontal, 10)
            .padding(.vertical, 5)
            .background(expert ? Palette.primary : Palette.surfaceLow)
            .foregroundStyle(expert ? Palette.onPrimary : Palette.onSurfaceVariant)
            .clipShape(Capsule())
            .overlay(
                Capsule().strokeBorder(Palette.outlineVariant.opacity(expert ? 0 : 0.25), lineWidth: 1)
            )
        }
        .buttonStyle(.plain)
    }
}
