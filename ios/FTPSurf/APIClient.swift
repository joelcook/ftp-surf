// APIClient wraps URLSession with the base URL (from Info.plist) and a pair
// of JSON coder/decoder configured for the Go server's wire format
// (RFC3339 / ISO8601 timestamps). Zero third-party dependencies.

import Foundation

enum APIError: LocalizedError {
    case missingBaseURL
    case http(Int, String)
    case decode(Error)
    case network(Error)

    var errorDescription: String? {
        switch self {
        case .missingBaseURL: return "FTPSurfBaseURL missing from Info.plist"
        case .http(let code, let body): return "server returned \(code): \(body)"
        case .decode(let e): return "decode failed: \(e.localizedDescription)"
        case .network(let e): return "network: \(e.localizedDescription)"
        }
    }
}

final class APIClient {
    static let shared = APIClient()

    let baseURL: URL?

    private let decoder: JSONDecoder = {
        let d = JSONDecoder()
        d.dateDecodingStrategy = .custom { dec in
            let c = try dec.singleValueContainer()
            let s = try c.decode(String.self)
            if let t = APIClient.iso8601WithFractional.date(from: s) { return t }
            if let t = APIClient.iso8601.date(from: s) { return t }
            throw DecodingError.dataCorruptedError(in: c, debugDescription: "bad date: \(s)")
        }
        return d
    }()

    private let encoder: JSONEncoder = {
        let e = JSONEncoder()
        e.dateEncodingStrategy = .iso8601
        return e
    }()

    private static let iso8601: ISO8601DateFormatter = {
        let f = ISO8601DateFormatter()
        f.formatOptions = [.withInternetDateTime]
        return f
    }()

    private static let iso8601WithFractional: ISO8601DateFormatter = {
        let f = ISO8601DateFormatter()
        f.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
        return f
    }()

    init() {
        let s = Bundle.main.object(forInfoDictionaryKey: "FTPSurfBaseURL") as? String
        self.baseURL = s.flatMap { URL(string: $0) }
    }

    func get<T: Decodable>(_ path: String, as type: T.Type) async throws -> T {
        guard let base = baseURL else { throw APIError.missingBaseURL }
        let url = base.appendingPathComponent(path)
        var req = URLRequest(url: url)
        req.setValue("application/json", forHTTPHeaderField: "Accept")
        return try await send(req, as: type)
    }

    func post<T: Decodable, B: Encodable>(_ path: String, body: B, as type: T.Type) async throws -> T {
        guard let base = baseURL else { throw APIError.missingBaseURL }
        let url = base.appendingPathComponent(path)
        var req = URLRequest(url: url)
        req.httpMethod = "POST"
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
        req.setValue("application/json", forHTTPHeaderField: "Accept")
        req.httpBody = try encoder.encode(body)
        return try await send(req, as: type)
    }

    private func send<T: Decodable>(_ req: URLRequest, as: T.Type) async throws -> T {
        let data: Data
        let resp: URLResponse
        do {
            (data, resp) = try await URLSession.shared.data(for: req)
        } catch {
            throw APIError.network(error)
        }
        if let http = resp as? HTTPURLResponse, http.statusCode >= 400 {
            throw APIError.http(http.statusCode, String(data: data, encoding: .utf8) ?? "")
        }
        do {
            return try decoder.decode(T.self, from: data)
        } catch {
            throw APIError.decode(error)
        }
    }
}
