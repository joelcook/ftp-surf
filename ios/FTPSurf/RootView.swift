// RootView — Coastal Horizon tab shell. Tab accent tracks Palette.primary so
// the bottom bar feels like the web's floating dock: slate glyphs on a
// warm-sand bed. Selection binds to Router.selectedTab so push taps can
// switch tabs from outside the view tree.

import SwiftUI
import UIKit

struct RootView: View {
    @EnvironmentObject var router: Router

    init() {
        // Soft sand background for the tab bar so it reads as a layered
        // surface, not a hard system chrome.
        let appearance = UITabBarAppearance()
        appearance.configureWithOpaqueBackground()
        appearance.backgroundColor = UIColor(red: 0xe9/255, green: 0xec/255, blue: 0xdf/255, alpha: 1.0)
        appearance.stackedLayoutAppearance.normal.iconColor = UIColor(red: 0x42/255, green: 0x49/255, blue: 0x3f/255, alpha: 1.0)
        appearance.stackedLayoutAppearance.normal.titleTextAttributes = [
            .foregroundColor: UIColor(red: 0x42/255, green: 0x49/255, blue: 0x3f/255, alpha: 1.0)
        ]
        UITabBar.appearance().standardAppearance = appearance
        UITabBar.appearance().scrollEdgeAppearance = appearance
    }

    var body: some View {
        TabView(selection: $router.selectedTab) {
            NowView()
                .tabItem { Label("Now", systemImage: "water.waves") }
                .tag(AppTab.now)

            ForecastView()
                .tabItem { Label("7-Day", systemImage: "calendar") }
                .tag(AppTab.forecast)

            SessionsView()
                .tabItem { Label("Sessions", systemImage: "list.bullet.rectangle") }
                .tag(AppTab.sessions)

            CalibrationView()
                .tabItem { Label("Calibration", systemImage: "chart.xyaxis.line") }
                .tag(AppTab.calibration)
        }
        .tint(Palette.primary)
    }
}
