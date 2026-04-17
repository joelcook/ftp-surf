// UIKit bridge that SwiftUI still needs for APNs callbacks. SwiftUI's
// own App lifecycle doesn't expose didRegisterForRemoteNotificationsWithDeviceToken,
// so we keep a small UIApplicationDelegate and forward the two calls into
// PushManager.

import UIKit

final class AppDelegate: NSObject, UIApplicationDelegate {
    func application(_ application: UIApplication,
                     didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]? = nil) -> Bool {
        return true
    }

    func application(_ application: UIApplication,
                     didRegisterForRemoteNotificationsWithDeviceToken deviceToken: Data) {
        Task { @MainActor in PushManager.shared.didRegister(deviceToken: deviceToken) }
    }

    func application(_ application: UIApplication,
                     didFailToRegisterForRemoteNotificationsWithError error: Error) {
        Task { @MainActor in PushManager.shared.didFailRegistration(error) }
    }
}
