// SessionsStore holds the recent sessions list and handles session creation.
// A tiny pending-write queue lets the user log a session offline; retries on
// the next refresh() call.

import Foundation

@MainActor
final class SessionsStore: ObservableObject {
    @Published var sessions: [Session] = []
    @Published var calibration: CalibrationResponse?
    @Published var isLoading = false
    @Published var lastError: String?

    private let cache = CacheFile<[Session]>(name: "sessions.json")
    private let pendingCache = CacheFile<[SessionDraft]>(name: "sessions_pending.json")

    init() {
        sessions = cache.load() ?? []
    }

    func refresh() async {
        isLoading = true
        defer { isLoading = false }
        lastError = nil

        await flushPending()

        if let resp = try? await APIClient.shared.get("api/sessions?limit=50", as: SessionsResponse.self) {
            sessions = resp.sessions
            cache.save(resp.sessions)
        }
        if let cal = try? await APIClient.shared.get("api/calibration", as: CalibrationResponse.self) {
            calibration = cal
        }
    }

    func submit(_ draft: SessionDraft) async -> Bool {
        do {
            _ = try await APIClient.shared.post("api/sessions", body: draft, as: SessionCreated.self)
            await refresh()
            return true
        } catch {
            // Queue locally; user flow doesn't block.
            queuePending(draft)
            lastError = error.localizedDescription
            return false
        }
    }

    private func queuePending(_ d: SessionDraft) {
        var pending = pendingCache.load() ?? []
        pending.append(d)
        pendingCache.save(pending)
    }

    private func flushPending() async {
        var pending = pendingCache.load() ?? []
        guard !pending.isEmpty else { return }
        var remaining: [SessionDraft] = []
        for draft in pending {
            do {
                _ = try await APIClient.shared.post("api/sessions", body: draft, as: SessionCreated.self)
            } catch {
                remaining.append(draft)
            }
        }
        pending = remaining
        pendingCache.save(pending)
    }

    func fetchPeakRecommendation(at ts: Int64) async -> PeakRecommendation? {
        try? await APIClient.shared.get("api/peak?at=\(ts)", as: PeakRecommendation.self)
    }
}
