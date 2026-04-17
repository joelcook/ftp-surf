// LogSessionView is the session-entry form. Asks the /api/peak endpoint for
// a bandit-recommended peak when opened, pre-selects it, but the user can
// override. On submit, POSTs to /api/sessions through SessionsStore.

import SwiftUI

struct LogSessionView: View {
    @EnvironmentObject var store: SessionsStore
    @Environment(\.dismiss) var dismiss

    @State private var sessionStart = Date()
    @State private var sessionEnd: Date?
    @State private var rating: Double = 50
    @State private var peak: String = ""
    @State private var equipment: String = ""
    @State private var notes: String = ""
    @State private var barState: String = "unknown"
    @State private var recommendation: PeakRecommendation?
    @State private var submitting = false
    @State private var errorText: String?

    private let peaks = ["", "first", "second", "third", "ok_signs", "other"]
    private let barStates = ["unknown", "post-bypass", "normal", "pre-dredge", "storm-reset"]

    var body: some View {
        NavigationStack {
            Form {
                Section("When") {
                    DatePicker("Start", selection: $sessionStart)
                }

                Section("How was it?") {
                    VStack(alignment: .leading, spacing: 8) {
                        HStack {
                            Text("Rating").foregroundStyle(Palette.onSurfaceVariant)
                            Spacer()
                            StarRow(stars: StarRating.stars(for: Int(rating)), size: 16)
                            Text("\(Int(rating))")
                                .font(.system(size: 16, weight: .bold, design: .rounded).monospacedDigit())
                                .foregroundStyle(Palette.onSurface)
                        }
                        Slider(value: $rating, in: 0...100, step: 1)
                            .tint(Palette.primary)
                    }
                }

                Section("Peak") {
                    if let r = recommendation, !r.recommended.isEmpty {
                        HStack {
                            Image(systemName: "sparkles")
                            Text("Bandit says: \(label(for: r.recommended))")
                            Spacer()
                        }
                        .font(.caption)
                        .foregroundStyle(.secondary)
                    }
                    Picker("Peak", selection: $peak) {
                        ForEach(peaks, id: \.self) { p in
                            Text(p.isEmpty ? "—" : label(for: p)).tag(p)
                        }
                    }
                }

                Section("Context") {
                    Picker("Bar state", selection: $barState) {
                        ForEach(barStates, id: \.self) { Text($0).tag($0) }
                    }
                    TextField("Equipment", text: $equipment)
                    TextField("Notes", text: $notes, axis: .vertical).lineLimit(1...5)
                }

                if let errorText {
                    Section { Text(errorText).foregroundStyle(.red) }
                }
            }
            .scrollContentBackground(.hidden)
            .background(Palette.surface.ignoresSafeArea())
            .navigationTitle("Log Session")
            .navigationBarTitleDisplayMode(.inline)
            .tint(Palette.primary)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Cancel") { dismiss() }
                }
                ToolbarItem(placement: .primaryAction) {
                    Button {
                        Task { await submit() }
                    } label: {
                        if submitting {
                            ProgressView()
                        } else {
                            Text("Save").bold()
                        }
                    }
                    .disabled(submitting)
                }
            }
            .task { await loadRecommendation() }
        }
    }

    private func loadRecommendation() async {
        let ts = Int64(sessionStart.timeIntervalSince1970)
        if let r = await store.fetchPeakRecommendation(at: ts) {
            recommendation = r
            if peak.isEmpty { peak = r.recommended }
        }
    }

    private func submit() async {
        submitting = true
        defer { submitting = false }
        let draft = SessionDraft(
            sessionStart: sessionStart,
            sessionEnd: sessionEnd,
            rating: Int(rating),
            peak: peak.isEmpty ? nil : peak,
            equipment: equipment.isEmpty ? nil : equipment,
            notes: notes.isEmpty ? nil : notes,
            barState: barState,
            peakContext: recommendation?.context,
            peakPullId: recommendation?.pullId
        )
        let ok = await store.submit(draft)
        if ok {
            dismiss()
        } else {
            errorText = store.lastError ?? "save failed — queued for retry"
        }
    }

    private func label(for peak: String) -> String {
        switch peak {
        case "first": return "First Peak"
        case "second": return "Second Peak"
        case "third": return "Third Peak"
        case "ok_signs": return "OK Signs"
        case "other": return "Other"
        default: return peak
        }
    }
}
