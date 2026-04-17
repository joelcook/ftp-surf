// NowView is the landing hero. Coastal Horizon layout: gradient hero panel
// with a stylized wave shape at the foot, a glass info card floating over
// it, casual star rating + human label first, raw 0-100 numbers reserved
// for expert mode.

import SwiftUI

struct NowView: View {
    @EnvironmentObject var store: ForecastStore
    @EnvironmentObject var router: Router
    @AppStorage("fp-expert") var expert: Bool = false

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: 24) {
                    if let current = store.now?.current {
                        heroCard(current)
                        upcomingPeek
                        if expert {
                            factorTiles(current)
                        }
                        bestWindows
                        if expert {
                            health
                        }
                    } else if store.isLoading {
                        ProgressView()
                            .frame(maxWidth: .infinity, minHeight: 200)
                    } else {
                        emptyState
                    }
                }
                .padding(.horizontal, 16)
                .padding(.top, 8)
                .padding(.bottom, 40)
            }
            .scrollContentBackground(.hidden)
            .background(Palette.surface.ignoresSafeArea())
            .refreshable { await store.refresh() }
            .navigationTitle("FP Surf")
            .toolbar {
                ToolbarItem(placement: .topBarTrailing) { ExpertToggleButton() }
            }
            .overlay(alignment: .top) {
                if store.isLoading && store.now != nil {
                    refreshingBanner
                }
            }
        }
    }

    private func heroCard(_ h: Hour) -> some View {
        ZStack(alignment: .bottomLeading) {
            // Gradient hero
            Palette.heroGradient
            WaveShape()
                .fill(Color.white.opacity(0.08))
                .frame(height: 120)
                .frame(maxHeight: .infinity, alignment: .bottom)
            // Floating glass card
            VStack(alignment: .leading, spacing: 12) {
                VStack(alignment: .leading, spacing: 4) {
                    Text("Fort Pierce Inlet")
                        .font(.system(size: 22, weight: .bold, design: .rounded))
                        .foregroundStyle(Palette.onSurface)
                    if let ago = store.now?.computedAtMinAgo {
                        Text("Live · \(ago)m ago")
                            .font(.system(size: 11, weight: .semibold))
                            .textCase(.uppercase)
                            .kerning(0.8)
                            .foregroundStyle(Palette.onSurfaceVariant)
                    }
                }

                HStack(alignment: .center, spacing: 10) {
                    StarRow(stars: StarRating.stars(for: h.score), size: 22)
                    Text(h.label)
                        .font(.system(size: 15, weight: .semibold, design: .rounded))
                        .foregroundStyle(Palette.onSurface)
                    if expert {
                        Text("\(h.score)")
                            .font(.system(size: 13, weight: .bold, design: .rounded))
                            .monospacedDigit()
                            .padding(.horizontal, 8).padding(.vertical, 2)
                            .background(Palette.surfaceLow)
                            .foregroundStyle(Palette.onSurfaceVariant)
                            .clipShape(Capsule())
                    }
                }

                chipsRow(h)

                Divider().overlay(Palette.outlineVariant.opacity(0.25))

                statsRow(h)

                if expert {
                    NavigationLink(value: h) {
                        HStack(spacing: 6) {
                            Text("View factor breakdown")
                                .font(.system(size: 11, weight: .semibold))
                                .textCase(.uppercase)
                                .kerning(0.8)
                            Image(systemName: "arrow.right")
                                .font(.system(size: 11, weight: .semibold))
                        }
                        .foregroundStyle(Palette.primary)
                        .frame(maxWidth: .infinity)
                    }
                    .buttonStyle(.plain)
                }
            }
            .padding(20)
            .background(.ultraThinMaterial)
            .background(Palette.surfaceLowest.opacity(0.85))
            .clipShape(RoundedRectangle(cornerRadius: 20))
            .overlay(
                RoundedRectangle(cornerRadius: 20)
                    .strokeBorder(Palette.outlineVariant.opacity(0.15), lineWidth: 1)
            )
            .padding(20)
        }
        .frame(maxWidth: .infinity, minHeight: 260)
        .clipShape(RoundedRectangle(cornerRadius: 24))
        .shadow(color: Palette.ambientShadow, radius: 24, x: 0, y: 12)
        .navigationDestination(for: Hour.self) { HourDetailView(hour: $0) }
    }

    private func chipsRow(_ h: Hour) -> some View {
        HStack(spacing: 6) {
            if h.parkAccess == "pass" {
                chip("Pass only",
                     bg: Palette.primaryContainer,
                     fg: Palette.onPrimaryContainer)
            }
            if let risk = h.lightningRisk {
                chip("⚡ \(h.lightningEvent ?? "Storm")",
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

    private func statsRow(_ h: Hour) -> some View {
        HStack(alignment: .center, spacing: 0) {
            statTile(icon: "water.waves", value: Fmt.oneDP(h.swellHFt), unit: "ft",
                     subtitle: "\(Fmt.zeroDP(h.swellPS))s · \(Fmt.cardinal(h.swellDirDeg))")
            Divider().frame(height: 44).overlay(Palette.outlineVariant.opacity(0.25))
            statTile(icon: "wind", value: Fmt.zeroDP(h.windKt), unit: "kt",
                     subtitle: Fmt.cardinal(h.windDir))
            Divider().frame(height: 44).overlay(Palette.outlineVariant.opacity(0.25))
            statTile(icon: "drop", value: Fmt.oneDP(h.tideFt), unit: "ft",
                     subtitle: "tide")
        }
    }

    private func statTile(icon: String, value: String, unit: String, subtitle: String) -> some View {
        VStack(spacing: 4) {
            Image(systemName: icon)
                .font(.system(size: 20, weight: .semibold))
                .foregroundStyle(Palette.primary)
            HStack(alignment: .firstTextBaseline, spacing: 2) {
                Text(value)
                    .font(.system(size: 20, weight: .bold, design: .rounded))
                    .monospacedDigit()
                    .foregroundStyle(Palette.onSurface)
                Text(unit)
                    .font(.system(size: 12, weight: .medium))
                    .foregroundStyle(Palette.onSurfaceVariant)
            }
            Text(subtitle)
                .font(.system(size: 10, weight: .semibold))
                .textCase(.uppercase)
                .kerning(0.6)
                .foregroundStyle(Palette.onSurfaceVariant)
        }
        .frame(maxWidth: .infinity)
    }

    private func factorTiles(_ h: Hour) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            Text("Factors")
                .font(.system(size: 18, weight: .bold, design: .rounded))
                .foregroundStyle(Palette.onSurface)
            LazyVGrid(columns: [GridItem(.adaptive(minimum: 100), spacing: 10)], spacing: 10) {
                ForEach([
                    ("Jetty", h.jetty), ("Tide", h.tide), ("Wind", h.wind),
                    ("Shadow", h.shadow), ("Bar", h.bar),
                ], id: \.0) { name, value in
                    VStack(alignment: .leading, spacing: 2) {
                        Text(name)
                            .font(.system(size: 10, weight: .semibold))
                            .textCase(.uppercase)
                            .kerning(0.6)
                            .foregroundStyle(Palette.onSurfaceVariant)
                        Text(Fmt.oneDP(value))
                            .font(.system(size: 18, weight: .bold, design: .rounded))
                            .monospacedDigit()
                            .foregroundStyle(ScoreColor.factorTone(value))
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(12)
                    .background(Palette.surfaceLowest)
                    .clipShape(RoundedRectangle(cornerRadius: 14))
                    .shadow(color: Palette.ambientShadow, radius: 12, x: 0, y: 4)
                }
            }
        }
    }

    private var upcoming: [Hour] {
        let start = store.now?.current?.ts ?? Date()
        return store.series.filter { $0.ts >= start }
    }

    @ViewBuilder
    private var upcomingPeek: some View {
        if !upcoming.isEmpty {
            let peek = Array(upcoming.prefix(6))
            VStack(alignment: .leading, spacing: 10) {
                HStack {
                    Text("Next hours")
                        .font(.system(size: 18, weight: .bold, design: .rounded))
                        .foregroundStyle(Palette.onSurface)
                    Spacer()
                    Button {
                        router.selectedTab = .forecast
                    } label: {
                        Text("7-day →")
                            .font(.system(size: 11, weight: .semibold))
                            .textCase(.uppercase)
                            .kerning(0.8)
                            .foregroundStyle(Palette.primary)
                    }
                    .buttonStyle(.plain)
                }
                ScrollView(.horizontal, showsIndicators: false) {
                    HStack(spacing: 10) {
                        ForEach(peek) { h in
                            NavigationLink(value: h) {
                                VStack(alignment: .center, spacing: 6) {
                                    Text(Fmt.hour.string(from: h.ts))
                                        .font(.system(size: 10, weight: .semibold))
                                        .textCase(.uppercase)
                                        .kerning(0.6)
                                        .foregroundStyle(Palette.onSurfaceVariant)
                                    Text("\(Fmt.zeroDP(h.swellHFt))ft")
                                        .font(.system(size: 18, weight: .bold, design: .rounded))
                                        .foregroundStyle(Palette.onSurface)
                                    StarRow(stars: StarRating.stars(for: h.score), size: 11)
                                    if expert {
                                        Text("\(h.score)")
                                            .font(.system(size: 10, weight: .bold, design: .rounded))
                                            .monospacedDigit()
                                            .foregroundStyle(Palette.onSurfaceVariant)
                                    }
                                }
                                .frame(width: 80)
                                .padding(.vertical, 12)
                                .background(Palette.surfaceLowest)
                                .clipShape(RoundedRectangle(cornerRadius: 14))
                                .shadow(color: Palette.ambientShadow, radius: 12, x: 0, y: 4)
                            }
                            .buttonStyle(.plain)
                        }
                    }
                    .padding(.horizontal, 1)
                }
            }
        }
    }

    @ViewBuilder
    private var bestWindows: some View {
        if let windows = store.now?.bestWindows, !windows.isEmpty {
            VStack(alignment: .leading, spacing: 10) {
                Text("Best windows")
                    .font(.system(size: 18, weight: .bold, design: .rounded))
                    .foregroundStyle(Palette.onSurface)
                VStack(spacing: 10) {
                    ForEach(windows) { w in
                        Button {
                            router.openForecastHour(targetTs: Int64(w.start.timeIntervalSince1970))
                        } label: {
                            HStack(alignment: .center) {
                                VStack(alignment: .leading, spacing: 2) {
                                    Text(Fmt.dayHour.string(from: w.start))
                                        .font(.system(size: 15, weight: .semibold, design: .rounded))
                                        .foregroundStyle(Palette.onSurface)
                                    Text("\(w.hours)h window")
                                        .font(.system(size: 11, weight: .medium))
                                        .foregroundStyle(Palette.onSurfaceVariant)
                                }
                                Spacer()
                                VStack(alignment: .trailing, spacing: 2) {
                                    StarRow(stars: StarRating.stars(for: w.peak), size: 14)
                                    if expert {
                                        Text("peak \(w.peak)")
                                            .font(.system(size: 10, weight: .semibold))
                                            .textCase(.uppercase)
                                            .kerning(0.6)
                                            .foregroundStyle(Palette.onSurfaceVariant)
                                    }
                                }
                            }
                            .padding(16)
                            .background(Palette.surfaceLowest)
                            .clipShape(RoundedRectangle(cornerRadius: 16))
                            .shadow(color: Palette.ambientShadow, radius: 12, x: 0, y: 4)
                        }
                        .buttonStyle(.plain)
                    }
                }
            }
        }
    }

    @ViewBuilder
    private var health: some View {
        if let sources = store.now?.health, !sources.isEmpty {
            VStack(alignment: .leading, spacing: 10) {
                Text("Sources")
                    .font(.system(size: 18, weight: .bold, design: .rounded))
                    .foregroundStyle(Palette.onSurface)
                VStack(spacing: 6) {
                    ForEach(sources) { s in
                        HStack {
                            Circle()
                                .fill(s.fresh ? Color(hex: 0x5aa386) : Color(hex: 0xd97757))
                                .frame(width: 8, height: 8)
                            Text(s.source)
                                .font(.system(size: 13, weight: .semibold))
                                .foregroundStyle(Palette.onSurface)
                            Spacer()
                            Text("\(s.ageMin)m")
                                .font(.system(size: 11, weight: .medium).monospacedDigit())
                                .foregroundStyle(Palette.onSurfaceVariant)
                        }
                        .padding(.horizontal, 14)
                        .padding(.vertical, 10)
                        .background(Palette.surfaceLowest)
                        .clipShape(RoundedRectangle(cornerRadius: 12))
                    }
                }
            }
        }
    }

    private var emptyState: some View {
        VStack(spacing: 8) {
            Image(systemName: "water.waves")
                .font(.system(size: 40))
                .foregroundStyle(Palette.onSurfaceVariant.opacity(0.5))
            Text("No forecast yet")
                .font(.system(size: 16, weight: .semibold, design: .rounded))
                .foregroundStyle(Palette.onSurface)
            Text("Pull to refresh.")
                .font(.system(size: 13))
                .foregroundStyle(Palette.onSurfaceVariant)
        }
        .frame(maxWidth: .infinity, minHeight: 240)
    }

    private var refreshingBanner: some View {
        HStack(spacing: 8) {
            ProgressView().scaleEffect(0.7)
            Text("refreshing…")
                .font(.system(size: 11, weight: .semibold))
                .textCase(.uppercase)
                .kerning(0.6)
                .foregroundStyle(Palette.onSurfaceVariant)
        }
        .padding(.horizontal, 14).padding(.vertical, 6)
        .background(.ultraThinMaterial, in: Capsule())
        .padding(.top, 4)
    }
}

// Stylized wave shape for the hero footer.
struct WaveShape: Shape {
    func path(in rect: CGRect) -> Path {
        var p = Path()
        let midY = rect.height * 0.5
        p.move(to: CGPoint(x: 0, y: midY))
        p.addCurve(
            to: CGPoint(x: rect.width * 0.5, y: midY - 20),
            control1: CGPoint(x: rect.width * 0.15, y: midY + 10),
            control2: CGPoint(x: rect.width * 0.3, y: midY - 30)
        )
        p.addCurve(
            to: CGPoint(x: rect.width, y: midY - 5),
            control1: CGPoint(x: rect.width * 0.7, y: midY - 10),
            control2: CGPoint(x: rect.width * 0.85, y: midY + 5)
        )
        p.addLine(to: CGPoint(x: rect.width, y: rect.height))
        p.addLine(to: CGPoint(x: 0, y: rect.height))
        p.closeSubpath()
        return p
    }
}
