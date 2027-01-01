import Foundation
import SwiftUI

private struct PBNoticeItem: Decodable, Identifiable {
    let notificationId: String
    let kind: String
    let label: String
    let read: Bool
    let authoritative: Bool
    var id: String { notificationId }
}
private struct PBNoticeFeed: Decodable {
    let items: [PBNoticeItem]
    let unread: Int
    let authorityGeneration: Int
}
private struct PBNoticeOpen: Decodable {
    let route: String
    let read: Bool
    let authoritative: Bool
    let authorityGeneration: Int
}
private struct PBNoticePreferences: Decodable {
    let preferences: [String: Bool]
    let authorityGeneration: Int
}
private final class PBNoRedirect: NSObject, URLSessionTaskDelegate {
    func urlSession(_ session: URLSession, task: URLSessionTask, willPerformHTTPRedirection response: HTTPURLResponse,
                    newRequest request: URLRequest, completionHandler: @escaping (URLRequest?) -> Void) {
        completionHandler(nil)
    }
}
@MainActor
private final class PBNotificationModel: ObservableObject {
    @Published var items: [PBNoticeItem] = []
    @Published var unread = 0
    @Published var preferences: [String: Bool] = [:]
    @Published var status = ""
    private var epoch = 0
    private var generation = 0
    private let store = PuffBuddiesSecureSessionStore()
    private let delegate = PBNoRedirect()
    private lazy var client: URLSession = {
        let config = URLSessionConfiguration.ephemeral
        config.httpShouldSetCookies = false
        config.urlCache = nil
        config.timeoutIntervalForRequest = 8
        return URLSession(configuration: config, delegate: delegate, delegateQueue: nil)
    }()
    func clear() { epoch += 1; generation = 0; items = []; unread = 0; preferences = [:] }
    private func requireCurrent(_ expected: Int, _ token: String, _ next: Int) throws {
        guard expected == epoch, store.load() == token, next >= generation else {
            throw PuffBuddiesAuthorityError.staleGeneration
        }
        generation = next
    }
    private func request<T: Decodable>(_ path: String, method: String = "GET", body: [String: Any]? = nil,
                                       type: T.Type) async throws -> (T, Int, String) {
        guard let raw = Bundle.main.object(forInfoDictionaryKey: "PuffBuddiesAPIBase") as? String,
              let base = URLComponents(string: raw), base.scheme == "https", base.host != nil,
              base.user == nil, base.password == nil, base.query == nil, base.fragment == nil,
              base.path == "/api/puffbuddies/v1",
              let url = URL(string: raw + path),
              let token = store.load(), !token.isEmpty else { throw PuffBuddiesAuthorityError.insecureEndpoint }
        let expected = epoch
        var req = URLRequest(url: url, cachePolicy: .reloadIgnoringLocalCacheData)
        req.httpMethod = method
        req.setValue("Bearer " + token, forHTTPHeaderField: "Authorization")
        req.setValue("application/json", forHTTPHeaderField: "Accept")
        if let body = body {
            req.setValue("application/json", forHTTPHeaderField: "Content-Type")
            req.setValue(UUID().uuidString, forHTTPHeaderField: "Idempotency-Key")
            req.httpBody = try JSONSerialization.data(withJSONObject: body)
        }
        let (data, response) = try await client.data(for: req)
        guard let http = response as? HTTPURLResponse, http.statusCode == 200,
              data.count <= 65536 else { throw PuffBuddiesAuthorityError.insecureEndpoint }
        return (try JSONDecoder().decode(type, from: data), expected, token)
    }
    func refresh() async {
        epoch += 1
        let start = epoch
        items = []; unread = 0
        do {
            let (feed, expected, token) = try await request("/notifications", type: PBNoticeFeed.self)
            try requireCurrent(expected, token, feed.authorityGeneration)
            let kinds = Set(["MATCHED","MESSAGE_AVAILABLE","ACCOUNT_UPDATE","ELIGIBILITY_UPDATE","SAFETY_UPDATE"])
            items = feed.items.filter { !$0.authoritative && kinds.contains($0.kind) && $0.notificationId.range(of: "^[0-9a-f]{64}$", options: .regularExpression) != nil }
            unread = items.filter { !$0.read }.count
            status = ""
        } catch { if start == epoch { clear(); status = "Current notifications unavailable." } }
    }
    func loadPreferences() async {
        let start = epoch
        do {
            let (result, expected, token) = try await request("/notifications/preferences", type: PBNoticePreferences.self)
            try requireCurrent(expected, token, result.authorityGeneration)
            guard Set(result.preferences.keys) == Set(["matches","messages","account","safety"]) else { throw PuffBuddiesAuthorityError.insecureEndpoint }
            preferences = result.preferences
        } catch { if start == epoch { clear(); status = "Preferences unavailable." } }
    }
    func savePreferences() async {
        let start = epoch
        do {
            let (result, expected, token) = try await request("/notifications/preferences", method: "PUT", body: ["preferences": preferences], type: PBNoticePreferences.self)
            try requireCurrent(expected, token, result.authorityGeneration)
            preferences = result.preferences
            await refresh()
        } catch { if start == epoch { clear(); status = "Preferences unavailable." } }
    }
    func open(_ id: String) async -> String? {
        let start = epoch
        do {
            let (result, expected, token) = try await request("/notifications/open", method: "POST", body: ["notificationId": id], type: PBNoticeOpen.self)
            try requireCurrent(expected, token, result.authorityGeneration)
            guard result.read, !result.authoritative, ["matches","settings","entry","safety"].contains(result.route) else { throw PuffBuddiesAuthorityError.insecureEndpoint }
            clear()
            return result.route
        } catch { if start == epoch { clear(); status = "Notification no longer available." }; return nil }
    }
}
struct PBNotificationInbox: View {
    @Environment(\.scenePhase) private var phase
    @StateObject private var model = PBNotificationModel()
    let navigate: (String) -> Void
    var body: some View {
        List {
            Section("\(model.unread) unread") {
                Button("Refresh") { Task { await model.refresh() } }
                if !model.status.isEmpty { Text(model.status) }
                ForEach(model.items) { item in
                    Button((item.read ? "" : "Unread — ") + item.label) {
                        Task { if let route = await model.open(item.id) { navigate(route) } }
                    }
                }
            }
            Section("Private notification preferences") {
                Button("Load current preferences") { Task { await model.loadPreferences() } }
                if !model.preferences.isEmpty {
                    ForEach(["matches","messages","account","safety"], id: \.self) { key in
                        Toggle(key.capitalized, isOn: Binding(get: { model.preferences[key] == true }, set: { model.preferences[key] = $0 }))
                    }
                    Button("Save preferences") { Task { await model.savePreferences() } }
                }
            }
        }
        .navigationTitle("Notifications")
        .task { await model.refresh() }
        .onDisappear { model.clear() }
        .onChange(of: phase) { _, next in
            if next != .active { model.clear() }
            else { Task { await model.refresh() } }
        }
    }
}
