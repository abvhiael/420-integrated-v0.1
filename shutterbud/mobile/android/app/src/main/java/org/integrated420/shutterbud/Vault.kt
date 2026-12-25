package org.integrated420.shutterbud
import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Base64
import java.security.KeyStore
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

internal class Vault(context:Context,private val name:String="shutterbud-v1"){
 private val prefs=context.getSharedPreferences(name,Context.MODE_PRIVATE)
 private val alias="$name-aes"
 private val allowed=setOf("session","flow","pending","draft","installation","push","transfer")
 private fun key():SecretKey{
  val ks=KeyStore.getInstance("AndroidKeyStore").apply{load(null)}
  (ks.getKey(alias,null) as? SecretKey)?.let{return it}
  return KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES,"AndroidKeyStore").apply{
   init(KeyGenParameterSpec.Builder(alias,KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT).setKeySize(256).setBlockModes(KeyProperties.BLOCK_MODE_GCM).setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE).build())
  }.generateKey()
 }
 @Synchronized fun put(k:String,v:String){require(k in allowed&&v.toByteArray().size<=32768);val c=Cipher.getInstance("AES/GCM/NoPadding");c.init(Cipher.ENCRYPT_MODE,key());c.updateAAD("$name:$k".toByteArray());val raw=c.iv+c.doFinal(v.toByteArray());check(prefs.edit().putString(k,Base64.encodeToString(raw,Base64.NO_WRAP)).commit())}
 @Synchronized fun get(k:String):String?{require(k in allowed);val v=prefs.getString(k,null)?:return null;return try{val raw=Base64.decode(v,Base64.NO_WRAP);require(raw.size in 29..32800);val c=Cipher.getInstance("AES/GCM/NoPadding");c.init(Cipher.DECRYPT_MODE,key(),GCMParameterSpec(128,raw.copyOfRange(0,12)));c.updateAAD("$name:$k".toByteArray());String(c.doFinal(raw.copyOfRange(12,raw.size)),Charsets.UTF_8)}catch(_:Exception){remove(k);null}}
 @Synchronized fun remove(k:String){require(k in allowed);check(prefs.edit().remove(k).commit())}
 @Synchronized fun writeMedia(file:java.io.File, raw:ByteArray){
  require(raw.size in 1..12582912)
  val c=Cipher.getInstance("AES/GCM/NoPadding");c.init(Cipher.ENCRYPT_MODE,key());c.updateAAD("$name:media".toByteArray())
  val tmp=java.io.File(file.parentFile,file.name+".tmp")
  tmp.outputStream().use{it.write(c.iv+c.doFinal(raw));it.fd.sync()}
  check(tmp.renameTo(file))
 }
 @Synchronized fun readMedia(file:java.io.File):ByteArray{
  require(file.length() in 29L..12582940L);val raw=file.readBytes();val c=Cipher.getInstance("AES/GCM/NoPadding")
  c.init(Cipher.DECRYPT_MODE,key(),GCMParameterSpec(128,raw.copyOfRange(0,12)));c.updateAAD("$name:media".toByteArray())
  return c.doFinal(raw.copyOfRange(12,raw.size))
 }
 @Synchronized fun clear(){check(prefs.edit().clear().commit());KeyStore.getInstance("AndroidKeyStore").apply{load(null);deleteEntry(alias)}}
}
