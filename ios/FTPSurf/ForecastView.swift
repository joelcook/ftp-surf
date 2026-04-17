// ForecastView — Coastal Horizon 7-day layout. Each day is an expandable card
// with a star rating, daily peak label, and a 4-hour key-picks grid of tap
// targets (9am / 12pm / 3pm / 6pm). Today defaults to expanded. Tapping a
// picks button navigates to HourDetailView for that hour.

import SwiftUI

struct ForecastView: View {
    @EnvironmentObject var store: ForecastStore
    @EnvironmentObject var router: Router
    @AppStorage("fp-expert") var expert: Bool = false

    @State private var openDays: Set<String> = []

    var body: some View {
        NavigationStack {
            ScrollViewReader { proxy in
                ScrollView {
                    VStack(spacing: 16) {
                        header
                        LazyVStack(spacing: 16) {
                            ForEach(days, id: \.key) { day in
                                dayCard(day)
                                    .id(day.key)
                            }
                        }
                    }
                    .padding(.horizontal, 16)
                    .padding(.top, 8)
                    .padding(.bottom, 40)
                }
                .scrollContentBackground(.hidden)
                .background(Palette.surface.ignoresSafeArea())
                .navigationTitle("7-Day Forecast")
                .toolbar {
                    ToolbarItem(placement: .topBarTrailing) { ExpertToggleButton() }
                }
                .navigationDestination(for: Hour.self) { HourDetailView(hour: $0) }
                .refreshable { await store.refresh() }
                .onAppear {
                    if openDays.isEmpty, let first = days.first {
                        openDays.insert(first.key)
                    }
                    if let ts = router.consumePendingTarget() {
                        withAnimation { proxy.scrollTo(dayKey(forTs: ts), anchor: .top) }
                    }
                }
                .onChange(of: router.pendingForecastTargetTs) { _, ts in
                    if let ts {
                        let key = dayKey(forTs: ts)
                        openDays.insert(key)
                        withAnimation { proxy.scrollTo(key, anchor: .top) }
                        router.pendingForecastTargetTs = nil
                    }
                }
            }
        }
    }

    private var header: some View {
        HStack(alignment: .firstTextBaseline) {
            Text("Next 7 days")
                .font(.system(size: 22, weight: .bold, design: .rounded))
                .foregroundStyle(Palette.onSurface)
            Spacer()
            Text("tap a pick for details")
                .font(.system(size: 10, weight: .semibold))
                .textCase(.uppercase)
                .kerning(0.6)
                .foregroundStyle(Palette.onSurfaceVariant)
        }
        .padding(.horizontal, 4)
    }

    private func dayCard(_ d: DayGroup) -> some View {
        let open = openDays.contains(d.key)
        return VStack(alignment: .leading, spacing: 0) {
            Button {
                withAnimation(.easeInOut(duration: 0.2)) {
                    if open { openDays.remove(d.key) } else { openDays.insert(d.key) }
                }
            } label: {
                HStack(alignment: .center, spacing: 12) {
                    VStack(alignment: .leading, spacing: 2) {
                        Text(d.dayLabel)
                            .font(.system(size: 18, weight: .bold, design: .rounded))
                            .foregroundStyle(d.isToday ? Palette.primary : Palette.onSurface)
                        Text(d.subtitle)
                            .font(.system(size: 11, weight: .medium))
                            .foregroundStyle(Palette.onSurfaceVariant)
                    }
                    Spacer()
                    StarRow(stars: d.stars, size: 18)
                    Image(systemName: "chevron.down")
                        .font(.system(size: 13, weight: .semibold))
                        .foregroundStyle(Palette.onSurfaceVariant)
                        .rotationEffect(.degrees(open ? 180 : 0))
                }
            }
            .buttonStyle(.plain)
            if open {
                Divider()
                    .padding(.top, 16)
                    .padding(.bottom, 16)
                    .overlay(Palette.outlineVariant.opacity(0.18))
                keyPicksGrid(d.keyPicks)
            }
        }
        .padding(20)
        .background(Palette.surfaceLowest)
        .clipShape(RoundedRectangle(cornerRadius: 20))
        .shadow(color: Palette.ambientShadow, radius: 16, x: 0, y: 6)
    }

    private func keyPicksGrid(_ picks: [Hour]) -> some View {
        let cols = [GridItem(.flexible(), spacing: 8),
                    GridItem(.flexible(), spacing: 8),
                    GridItem(.flexible(), spacing: 8),
                    GridItem(.flexible(), spacing: 8)]
        return LazyVGrid(columns: cols, spacing: 0) {
            ForEach(picks) { h in
                NavigationLink(value: h) {
                    VStack(spacing: 4) {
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
                        if let risk = h.lightningRisk {
                            Text("⚡")
                                .font(.system(size: 10, weight: .bold))
                                .foregroundStyle(LightningChip.foreground(risk))
                        }
                    }
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, 10)
                    .background(Palette.surfaceLow)
                    .clipShape(RoundedRectangle(cornerRadius: 12))
                }
                .buttonStyle(.plain)
            }
        }
    }

    // MARK: - Day grouping

    private struct DayGroup {
        let key: String          // ISO date string for scroll identification
        let date: Date
        let dayLabel: String     // "Today" | "Tomorrow" | "Friday"
        let subtitle: String     // "Solid fun · 3–5ft"
        let stars: Int
        let keyPicks: [Hour]     // up to 4 picks at 9/12/15/18
        let isToday: Bool
    }

    private var days: [DayGroup] {
        let cal = Calendar.current
        var buckets: [String: [Hour]] = [:]
        var order: [String] = []
        for h in store.series {
            let day = cal.startOfDay(for: h.ts)
            let key = ISO8601DateFormatter().string(from: day)
            if buckets[key] == nil {
                order.append(key)
                buckets[key] = []
            }
            buckets[key]?.append(h)
        }
        let today = cal.startOfDay(for: Date())
        return order.compactMap { key -> DayGroup? in
            guard let rows = buckets[key], let first = rows.first else { return nil }
            let peak = rows.max(by: { $0.score < $1.score })?.score ?? 0
            let swellLo = rows.min(by: { $0.swellHFt < $1.swellHFt })?.swellHFt ?? 0
            let swellHi = rows.max(by: { $0.swellHFt < $1.swellHFt })?.swellHFt ?? 0
            let swellRange: String = {
                let lo = Int(round(swellLo))
                let hi = Int(round(swellHi))
                return lo == hi ? "\(lo)ft" : "\(lo)–\(hi)ft"
            }()
            let peakLabel = rows.max(by: { $0.score < $1.score })?.label ?? ""
            let subtitle = "\(peakLabel) · \(swellRange)"
            let day = cal.startOfDay(for: first.ts)
            return DayGroup(
                key: key,
                date: day,
                dayLabel: humanDayLabel(for: day, today: today),
                subtitle: subtitle,
                stars: StarRating.stars(for: peak),
                keyPicks: keyPicks(from: rows),
                isToday: cal.isDate(day, inSameDayAs: today)
            )
        }
    }

    private func humanDayLabel(for date: Date, today: Date) -> String {
        let cal = Calendar.current
        if cal.isDate(date, inSameDayAs: today) { return "Today" }
        if let tomorrow = cal.date(byAdding: .day, value: 1, to: today),
           cal.isDate(date, inSameDayAs: tomorrow) { return "Tomorrow" }
        let f = DateFormatter()
        f.dateFormat = "EEEE"
        return f.string(from: date)
    }

    private func keyPicks(from rows: [Hour]) -> [Hour] {
        let cal = Calendar.current
        let targets = [9, 12, 15, 18]
        return targets.compactMap { hour in
            rows.min { a, b in
                let aDiff = abs(cal.component(.hour, from: a.ts) - hour)
                let bDiff = abs(cal.component(.hour, from: b.ts) - hour)
                return aDiff < bDiff
            }
        }
    }

    private func dayKey(forTs ts: Int64) -> String {
        let cal = Calendar.current
        let date = cal.startOfDay(for: Date(timeIntervalSince1970: TimeInterval(ts)))
        return ISO8601DateFormatter().string(from: date)
    }
}
