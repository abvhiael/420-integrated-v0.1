import Foundation
import Security
final class PuffBuddiesSecureSessionStore {
    private let service="org.420integrated.puffbuddies"
    private func query(_ account:String)->[String:Any] {
        [kSecClass as String:kSecClassGenericPassword,kSecAttrService as String:service,kSecAttrAccount as String:account]
    }
    func write(_ account:String,_ data:Data)throws {
        try pbRequire(data.count>0 && data.count<=262144)
        let q=query(account)
        let update=SecItemUpdate(q as CFDictionary,[kSecValueData as String:data] as CFDictionary)
        if update==errSecItemNotFound {
            var add=q;add[kSecAttrAccessible as String]=kSecAttrAccessibleWhenUnlockedThisDeviceOnly
            add[kSecValueData as String]=data
            try pbRequire(SecItemAdd(add as CFDictionary,nil)==errSecSuccess)
        }else{try pbRequire(update==errSecSuccess)}
    }
    func read(_ account:String)->Data? {
        var q=query(account);q[kSecReturnData as String]=true;q[kSecMatchLimit as String]=kSecMatchLimitOne
        var item:CFTypeRef?
        guard SecItemCopyMatching(q as CFDictionary,&item)==errSecSuccess else{return nil}
        return item as? Data
    }
    func remove(_ account:String)throws{
        let status=SecItemDelete(query(account) as CFDictionary)
        try pbRequire(status==errSecSuccess || status==errSecItemNotFound)
    }
    func save(_ token:String)throws {try pbRequire(pbMatch(token,"^[0-9a-f]{64}$"));try write("session",Data(token.utf8))}
    func load()->String? {guard let data=read("session"),let token=String(data:data,encoding:.utf8),pbMatch(token,"^[0-9a-f]{64}$") else{return nil};return token}
    func clear()throws {try remove("session")}
}
