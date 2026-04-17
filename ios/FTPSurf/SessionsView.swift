// SessionsView — Coastal Horizon sessions list. Soft card rows over the
// sand canvas, no dividers, rating chip on the trailing edge. "Log a session"
// opens LogSessionView as a sheet.

import SwiftUI

struct SessionsView: View {
    @EnvironmentObject var store: SessionsStore
    @State private var showingLogger = false

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: 14) {
                    if store.sessions.isEmpty {
                        emptyState
                    } else {
                        LazyVStack(spacing: 12) {
                            ForEach(store.sessions) { s in
                                sessionRow(s)
                            }
                        }
                    }
                }
                .padding(.horizontal, 16)
                .padding(.top, 8)
                .padding(.bottom, 80)
            }
            .scrollContentBackground(.hidden)
            .background(Palette.surface.ignoresSafeArea())
            .navigationTitle("Sessions")
            .toolbar {
                ToolbarItem(placement: .primaryAction) {
                    Button {
                        showingLogger = true
                    } label: {
                        Label("Log", systemImage: "plus")
                            .font(.system(size: 13, weight: .semibold))
                    }
                    .tint(Palette.primary)
                }
            }
            .refreshable { await store.refresh() }
            .sheet(isPresented: $showingLogger) {
                LogSessionView()
                    .environmentObject(store)
            }
        }
    }

    private func sessionRow(_ s: Session) -> some View {
        HStack(alignment: .top, spacing: 12) {
            VStack(alignment: .leading, spacing: 6) {
                Text(Fmt.short.string(from: s.sessionStart))
                    .font(.system(size: 15, weight: .semibold, design: .rounded))
                    .foregroundStyle(Palette.onSurface)
                HStack(spacing: 6) {
                    if let p = s.peak, !p.isEmpty {
                        chip(p, bg: Palette.surfaceLow, fg: Palette.onSurfaceVariant)
                    }
                    if let bar = s.barState, !bar.isEmpty, bar != "unknown" {
                        chip("bar · \(bar)", bg: Palette.tertiaryContainer, fg: Palette.tertiary)
                    }
                }
                if let notes = s.notes, !notes.isEmpty {
                    Text(notes)
                        .font(.system(size: 12))
                        .foregroundStyle(Palette.onSurfaceVariant)
                        .lineLimit(2)
                }
            }
            Spacer(minLength: 0)
            VStack(alignment: .trailing, spacing: 4) {
                StarRow(stars: StarRating.stars(for: s.rating), size: 13)
                Text("\(s.rating)")
                    .font(.system(size: 22, weight: .bold, design: .rounded).monospacedDigit())
                    .foregroundStyle(Palette.onSurface)
                if let d = s.delta {
                    Text(d >= 0 ? "+\(d)" : "\(d)")
                        .font(.system(size: 11, weight: .semibold).monospacedDigit())
                        .foregroundStyle(
                            d >= 5 ? Color(hex: 0x2f855a) :
                            d <= -5 ? Color(hex: 0xb91c1c) :
                            Palette.onSurfaceVariant
                        )
                }
            }
        }
        .padding(16)
        .background(Palette.surfaceLowest)
        .clipShape(RoundedRectangle(cornerRadius: 18))
        .shadow(color: Palette.ambientShadow, radius: 14, x: 0, y: 6)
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

    private var emptyState: some View {
        VStack(spacing: 8) {
            Image(systemName: "figure.surfing")
                .font(.system(size: 40))
                .foregroundStyle(Palette.onSurfaceVariant.opacity(0.5))
            Text("No sessions yet")
                .font(.system(size: 16, weight: .semibold, design: .rounded))
                .foregroundStyle(Palette.onSurface)
            Text("Tap + to log your first.")
                .font(.system(size: 13))
                .foregroundStyle(Palette.onSurfaceVariant)
        }
        .frame(maxWidth: .infinity, minHeight: 240)
    }
}
