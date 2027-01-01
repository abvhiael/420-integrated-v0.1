import SwiftUI

@main
struct PuffBuddiesApp: App {
    @StateObject private var bridge = PuffBuddiesNativeBridge()
    @State private var path: [String] = []
    var body: some Scene {
        WindowGroup {
            NavigationStack(path: $path) {
                List {
                    Section("PuffBuddies") {
                        NavigationLink("Eligibility", value: "entry")
                        NavigationLink("Profile & photos", value: "profile")
                        NavigationLink("Discovery", value: "discovery")
                        NavigationLink("Matches & messaging", value: "matches")
                        NavigationLink("Notifications", value: "notifications")
                        NavigationLink("Safety", value: "safety")
                        NavigationLink("Settings", value: "settings")
                        NavigationLink("Premium", value: "premium")
                    }
                }
                .navigationDestination(for: String.self) { route in
                    switch route {
                    case "notifications": PBNotificationInbox { next in path = [next] }
                    case "entry": Text("Server-revalidated eligibility")
                    case "profile": Text("Profile editor and authorized media handoff")
                    case "discovery": Text("Authorized discovery results")
                    case "matches": Text("Current matches and Messenger entry")
                    case "safety": Text("Block • Report • Unmatch")
                    case "settings": Text("Visibility • Deactivate • Delete")
                    default: Text("Feature availability only")
                    }
                }
                .navigationTitle("PuffBuddies")
                .onAppear { bridge.restoreSession() }
            }
        }
    }
}
