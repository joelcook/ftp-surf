// HourDetailView — Coastal Horizon drill-down for a single forecast hour.
// This is the "View factor breakdown" destination. Raw numbers live here
// because a user who tapped through is already past the simple view.

import SwiftUI

struct HourDetailView: View {
    let hour: Hour
    @AppStorage("fp-expert") var expert: Bool = false

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 20) {
                header
                chipsRow
                statsTile
                if expert {
                    factors
                }
                if let r = hour.reasoning, !r.isEmpty {
                    reasoning(r)
                }
            }
            .padding(.horizontal, 16)
            .padding(.top, 8)
            .padding(.bottom, 40)
        }
        .scrollContentBackground(.hidden)
        .background(Palette.surface.ignoresSafeArea())
        .navigationTitle(Fmt.dayHour.string(from: hour.ts))
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            ToolbarItem(placement: .topBarTrailing) { ExpertToggleButton() }
        }
    }

    private var header: some View {
        ZStack(alignment: .bottomLeading) {
            Palette.heroGradient
            WaveShape()
                .fill(Color.white.opacity(0.08))
                .frame(height: 120)
                .frame(maxHeight: .infinity, alignment: .bottom)
            VStack(alignment: .leading, spacing: 10) {
                Text(hour.label)
                    .font(.system(size: 26, weight: .bold, design: .rounded))
                    .foregroundStyle(Color.white)
                StarRow(stars: StarRating.stars(for: hour.score), size: 26,
                        active: Color.white,
                        inactive: Color.white.opacity(0.3))
                if expert {
                    HStack(spacing: 8) {
                        Text("\(hour.score)")
                            .font(.system(size: 13, weight: .bold, design: .rounded))
                            .monospacedDigit()
                            .padding(.horizontal, 8).padding(.vertical, 3)
                            .background(Color.white.opacity(0.25))
                            .foregroundStyle(Color.white)
                            .clipShape(Capsule())
                        Text("generic \(hour.generic)")
                            .font(.system(size: 11, weight: .semibold))
                            .textCase(.uppercase)
                            .kerning(0.6)
                            .foregroundStyle(Color.white.opacity(0.85))
                    }
                }
            }
            .padding(22)
        }
        .frame(maxWidth: .infinity, minHeight: 160)
        .clipShape(RoundedRectangle(cornerRadius: 22))
        .shadow(color: Palette.ambientShadow, radius: 20, x: 0, y: 10)
    }

    private var chipsRow: some View {
        HStack(spacing: 6) {
            if hour.parkAccess == "pass" {
                chip("Pass only",
                     bg: Palette.primaryContainer,
                     fg: Palette.onPrimaryContainer)
            }
            if let risk = hour.lightningRisk, let event = hour.lightningEvent {
                chip("⚡ \(event)",
                     bg: LightningChip.background(risk),
                     fg: LightningChip.foreground(risk))
            }
            Spacer(minLength: 0)
        }
    }

    private func chip(_ text: String, bg: Color, fg: Color) -> some View {
        Text(text)
            .font(.system(size: 10, weight: .semibold))
            .textCase(.uppercase)
            .kerning(0.5)
            .padding(.horizontal, 8).padding(.vertical, 3)
            .background(bg)
            .foregroundStyle(fg)
            .clipShape(Capsule())
    }

    private var statsTile: some View {
        VStack(alignment: .leading, spacing: 14) {
            Text("Conditions")
                .font(.system(size: 12, weight: .semibold))
                .textCase(.uppercase)
                .kerning(0.8)
                .foregroundStyle(Palette.onSurfaceVariant)
            VStack(spacing: 10) {
                statRow(icon: "water.waves",
                        label: "Swell",
                        value: "\(Fmt.oneDP(hour.swellHFt))ft @ \(Fmt.zeroDP(hour.swellPS))s",
                        trailing: Fmt.cardinal(hour.swellDirDeg))
                statRow(icon: "wind",
                        label: "Wind",
                        value: "\(Fmt.zeroDP(hour.windKt))kt",
                        trailing: Fmt.cardinal(hour.windDir))
                statRow(icon: "drop",
                        label: "Tide",
                        value: "\(Fmt.oneDP(hour.tideFt))ft",
                        trailing: "")
            }
        }
        .coastalCard()
    }

    private func statRow(icon: String, label: String, value: String, trailing: String) -> some View {
        HStack(alignment: .center) {
            Image(systemName: icon)
                .font(.system(size: 16, weight: .semibold))
                .foregroundStyle(Palette.primary)
                .frame(width: 22)
            Text(label)
                .font(.system(size: 13, weight: .semibold))
                .foregroundStyle(Palette.onSurfaceVariant)
                .frame(width: 60, alignment: .leading)
            Text(value)
                .font(.system(size: 15, weight: .semibold, design: .rounded))
                .foregroundStyle(Palette.onSurface)
            Spacer()
            Text(trailing)
                .font(.system(size: 11, weight: .semibold))
                .textCase(.uppercase)
                .kerning(0.6)
                .foregroundStyle(Palette.onSurfaceVariant)
        }
    }

    private var factors: some View {
        VStack(alignment: .leading, spacing: 12) {
            Text("Factors")
                .font(.system(size: 12, weight: .semibold))
                .textCase(.uppercase)
                .kerning(0.8)
                .foregroundStyle(Palette.onSurfaceVariant)
            VStack(spacing: 10) {
                factorRow("Base", hour.base, percent: false)
                factorRow("Jetty", hour.jetty)
                factorRow("Tide", hour.tide)
                factorRow("Wind", hour.wind)
                factorRow("Shadow", hour.shadow)
                factorRow("Bar", hour.bar)
            }
        }
        .coastalCard()
    }

    private func factorRow(_ name: String, _ value: Double, percent: Bool = true) -> some View {
        HStack {
            Text(name)
                .font(.system(size: 13, weight: .semibold))
                .foregroundStyle(Palette.onSurface)
                .frame(width: 64, alignment: .leading)
            ProgressView(value: min(1, max(0, value / (percent ? 1.25 : 100))))
                .tint(ScoreColor.factorTone(value))
            Text(percent ? Fmt.oneDP(value) : Fmt.zeroDP(value))
                .font(.system(size: 13, weight: .bold).monospacedDigit())
                .foregroundStyle(ScoreColor.factorTone(value))
                .frame(width: 44, alignment: .trailing)
        }
    }

    private func reasoning(_ lines: [String]) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            Text("Why")
                .font(.system(size: 12, weight: .semibold))
                .textCase(.uppercase)
                .kerning(0.8)
                .foregroundStyle(Palette.onSurfaceVariant)
            VStack(alignment: .leading, spacing: 6) {
                ForEach(lines, id: \.self) { line in
                    HStack(alignment: .top, spacing: 8) {
                        Text("•")
                            .foregroundStyle(Palette.primary)
                        Text(line)
                            .font(.system(size: 13))
                            .foregroundStyle(Palette.onSurface)
                    }
                }
            }
        }
        .coastalCard()
    }
}
