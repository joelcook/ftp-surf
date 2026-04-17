// ForecastStore holds the current score + 7-day series and persists the
// last-known good response to Documents/forecast.json so cold launches
// render instantly while the network refresh runs behind the scenes.

import Foundation

@MainActor
final class ForecastStore: ObservableObject {
    @Published var now: NowResponse?
    @Published var series: [Hour] = []
    @Published var isLoading = false
    @Published var lastError: String?

    private let nowCache = CacheFile<NowResponse>(name: "now.json")
    private let seriesCache = CacheFile<[Hour]>(name: "forecast.json")

    init() {
        now = nowCache.load()
        series = seriesCache.load() ?? []
    }

    func refresh() async {
        isLoading = true
        defer { isLoading = false }
        lastError = nil
        async let nowTask = try? APIClient.shared.get("api/now", as: NowResponse.self)
        async let seriesTask = try? APIClient.shared.get("api/forecast?hours=168", as: ForecastResponse.self)
        let n = await nowTask
        let s = await seriesTask
        if let n {
            now = n
            nowCache.save(n)
        }
        if let s {
            series = s.hours
            seriesCache.save(s.hours)
        }
        if n == nil && s == nil {
            lastError = "offline — showing last-known"
        }
    }

    func hour(near ts: Int64) -> Hour? {
        series.min(by: { abs($0.ts.timeIntervalSince1970 - Double(ts)) < abs($1.ts.timeIntervalSince1970 - Double(ts)) })
    }
}

/// CacheFile persists a Codable blob to Documents. Silent on any failure.
struct CacheFile<T: Codable> {
    let name: String

    private var url: URL? {
        guard let dir = FileManager.default.urls(for: .documentDirectory, in: .userDomainMask).first else {
            return nil
        }
        return dir.appendingPathComponent(name)
    }

    func load() -> T? {
        guard let url, let data = try? Data(contentsOf: url) else { return nil }
        let d = JSONDecoder()
        d.dateDecodingStrategy = .iso8601
        return try? d.decode(T.self, from: data)
    }

    func save(_ value: T) {
        guard let url else { return }
        let e = JSONEncoder()
        e.dateEncodingStrategy = .iso8601
        if let data = try? e.encode(value) {
            try? data.write(to: url, options: .atomic)
        }
    }
}
