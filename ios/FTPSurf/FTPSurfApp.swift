// FTPSurf iOS app entry. SwiftUI app lifecycle with a UIKit AppDelegate
// adapter — SwiftUI still routes push callbacks through a UIApplicationDelegate,
// so @UIApplicationDelegateAdaptor is non-optional for APNs registration.

import SwiftUI

@main
struct FTPSurfApp: App {
    @UIApplicationDelegateAdaptor(AppDelegate.self) var appDelegate

    @StateObject private var forecastStore = ForecastStore()
    @StateObject private var sessionsStore = SessionsStore()
    @StateObject private var router = Router()

    var body: some Scene {
        WindowGroup {
            RootView()
                .environmentObject(forecastStore)
                .environmentObject(sessionsStore)
                .environmentObject(router)
                .task {
                    PushManager.shared.router = router
                    await PushManager.shared.requestAuthorization()
                    await forecastStore.refresh()
                    await sessionsStore.refresh()
                }
        }
    }
}
