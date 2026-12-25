import Foundation
import Security
struct Vault {
 let service:String
 init(_ service:String="org.integrated420.shutterbud.v1"){self.service=service}
 private let allowed:Set<String>=["session","flow","pending","draft","push","installation","transfer","mediaKey"]
 private func query(_ key:String)->[String:Any]{
  precondition(allowed.contains(key));return [kSecClass as String:kSecClassGenericPassword,kSecAttrService as String:service,kSecAttrAccount as String:key,kSecAttrSynchronizable as String:false]
 }
 func put(_ key:String,_ value:String)throws{
  guard value.utf8.count<=32768 else{throw NativeFailure.invalid};let raw=Data(value.utf8),q=query(key)
  var item=q;item[kSecValueData as String]=raw;item[kSecAttrAccessible as String]=kSecAttrAccessibleWhenUnlockedThisDeviceOnly
  let status=SecItemAdd(item as CFDictionary,nil)
  if status==errSecDuplicateItem {guard SecItemUpdate(q as CFDictionary,[kSecValueData as String:raw,kSecAttrAccessible as String:kSecAttrAccessibleWhenUnlockedThisDeviceOnly] as CFDictionary)==errSecSuccess else{throw NativeFailure.unavailable}}
  else if status != errSecSuccess {throw NativeFailure.unavailable}
 }
 func get(_ key:String)throws->String?{
  var q=query(key);q[kSecReturnData as String]=true;q[kSecMatchLimit as String]=kSecMatchLimitOne
  var result:CFTypeRef?;let status=SecItemCopyMatching(q as CFDictionary,&result)
  if status==errSecItemNotFound{return nil};guard status==errSecSuccess,let d=result as? Data,d.count<=32768,let s=String(data:d,encoding:.utf8) else{throw NativeFailure.unavailable};return s
 }
 func remove(_ key:String)throws{let s=SecItemDelete(query(key) as CFDictionary);guard s==errSecSuccess||s==errSecItemNotFound else{throw NativeFailure.unavailable}}
 func clear()throws{for key in allowed{try remove(key)}}
}
