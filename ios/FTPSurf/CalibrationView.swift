// CalibrationView — Coastal Horizon calibration summary. Shows bias stats
// as soft cards, residuals scatter as a subtle chart. This screen is
// expert-only by nature so it stays raw-numeric regardless of the toggle.

import SwiftUI
import Charts

struct CalibrationView: View {
    @EnvironmentObject var store: SessionsStore

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: 16) {
                    if let cal = store.calibration {
                        summaryRow(cal)
                        if !cal.recentResiduals.isEmpty {
                            chartCard(cal.recentResiduals)
                        }
                    } else if store.isLoading {
                        ProgressView().frame(maxWidth: .infinity, minHeight: 200)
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
            .navigationTitle("Calibration")
            .toolbar {
                ToolbarItem(placement: .topBarTrailing) { ExpertToggleButton() }
            }
        }
    }

    private func summaryRow(_ cal: CalibrationResponse) -> some View {
        HStack(spacing: 12) {
            stat("Sessions", value: "\(cal.count)")
            stat("Mean bias", value: Fmt.oneDP(cal.meanBias))
        }
    }

    private func stat(_ label: String, value: String) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            Text(label)
                .font(.system(size: 10, weight: .semibold))
                .textCase(.uppercase)
                .kerning(0.6)
                .foregroundStyle(Palette.onSurfaceVariant)
            Text(value)
                .font(.system(size: 24, weight: .bold, design: .rounded).monospacedDigit())
                .foregroundStyle(Palette.onSurface)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(16)
        .background(Palette.surfaceLowest)
        .clipShape(RoundedRectangle(cornerRadius: 16))
        .shadow(color: Palette.ambientShadow, radius: 12, x: 0, y: 4)
    }

    @ViewBuilder
    private func chartCard(_ points: [ResidualPoint]) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            Text("Forecast vs. rated")
                .font(.system(size: 12, weight: .semibold))
                .textCase(.uppercase)
                .kerning(0.8)
                .foregroundStyle(Palette.onSurfaceVariant)
            Chart(points) { p in
                PointMark(x: .value("Forecast", p.forecast),
                          y: .value("Actual", p.actual))
                    .foregroundStyle(Palette.primary)
            }
            .chartXScale(domain: 0...100)
            .chartYScale(domain: 0...100)
            .chartXAxisLabel("forecast")
            .chartYAxisLabel("rated")
            .frame(height: 220)
        }
        .coastalCard()
    }

    private var emptyState: some View {
        VStack(spacing: 8) {
            Image(systemName: "chart.xyaxis.line")
                .font(.system(size: 40))
                .foregroundStyle(Palette.onSurfaceVariant.opacity(0.5))
            Text("No calibration yet")
                .font(.system(size: 16, weight: .semibold, design: .rounded))
                .foregroundStyle(Palette.onSurface)
            Text("Log a few sessions to start.")
                .font(.system(size: 13))
                .foregroundStyle(Palette.onSurfaceVariant)
        }
        .frame(maxWidth: .infinity, minHeight: 240)
    }
}
