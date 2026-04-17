// PushManager owns the relationship between iOS and the FTP-Surf server:
// permission, APNs registration, token submission, and tap-through routing
// into the native UI. A single singleton because UNUserNotificationCenter's
// delegate is process-wide and we want one place that knows the current
// device token.

import Foundation
import UIKit
import UserNotifications

@MainActor
final class PushManager: NSObject, UNUserNotificationCenterDelegate {
    static let shared = PushManager()

    /// Set from the root App once the SwiftUI tree is constructed. When a push
    /// tap arrives with a target_ts, we publish it here and the UI switches to
    /// the Forecast tab and scrolls to that hour.
    weak var router: Router?

    private let installationID: String = {
        if let existing = UserDefaults.standard.string(forKey: "FTPSurfInstallationID") {
            return existing
        }
        let new = UUID().uuidString
        UserDefaults.standard.set(new, forKey: "FTPSurfInstallationID")
        return new
    }()

    override init() {
        super.init()
        UNUserNotificationCenter.current().delegate = self
    }

    func requestAuthorization() async {
        do {
            let granted = try await UNUserNotificationCenter.current()
                .requestAuthorization(options: [.alert, .sound, .badge])
            guard granted else {
                print("push: user denied notification permission")
                return
            }
            UIApplication.shared.registerForRemoteNotifications()
        } catch {
            print("push: requestAuthorization failed: \(error)")
        }
    }

    /// Called from AppDelegate on successful APNs registration. Submits the
    /// hex-encoded token to the server's /push/register endpoint.
    func didRegister(deviceToken: Data) {
        let hex = deviceToken.map { String(format: "%02x", $0) }.joined()
        Task { await submit(method: "POST", token: hex) }
    }

    func didFailRegistration(_ error: Error) {
        print("push: APNs registration failed: \(error)")
    }

    private func submit(method: String, token: String) async {
        guard let base = APIClient.shared.baseURL else { return }
        var req = URLRequest(url: base.appendingPathComponent("push/register"))
        req.httpMethod = method
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
        let body: [String: Any] = [
            "platform": "apns",
            "token": token,
            "installation_id": installationID,
        ]
        req.httpBody = try? JSONSerialization.data(withJSONObject: body)
        do {
            let (_, resp) = try await URLSession.shared.data(for: req)
            if let http = resp as? HTTPURLResponse, http.statusCode >= 400 {
                print("push: submit \(method) status \(http.statusCode)")
            }
        } catch {
            print("push: submit \(method) failed: \(error)")
        }
    }

    func userNotificationCenter(_ center: UNUserNotificationCenter,
                                willPresent notification: UNNotification) async -> UNNotificationPresentationOptions {
        return [.banner, .sound, .list]
    }

    func userNotificationCenter(_ center: UNUserNotificationCenter,
                                didReceive response: UNNotificationResponse) async {
        let info = response.notification.request.content.userInfo
        let ts: Int64?
        if let v = info["target_ts"] as? Int64 {
            ts = v
        } else if let v = info["target_ts"] as? NSNumber {
            ts = v.int64Value
        } else if let v = info["target_ts"] as? Int {
            ts = Int64(v)
        } else {
            ts = nil
        }
        if let ts {
            router?.openForecastHour(targetTs: ts)
        }
    }
}
