package org.fourtwenty.puffbuddies

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import java.security.KeyStore
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.spec.GCMParameterSpec
import android.util.Base64

class PuffBuddiesSecureSessionStore(private val context: Context) {
    private val alias="puffbuddies.session"
    private val prefs=context.getSharedPreferences("puffbuddies.secure",Context.MODE_PRIVATE)
    private fun key() = KeyStore.getInstance("AndroidKeyStore").run {
        load(null)
        (getKey(alias,null) as? javax.crypto.SecretKey) ?: run {
            val generator=KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES,"AndroidKeyStore")
            generator.init(KeyGenParameterSpec.Builder(alias,KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT)
                .setBlockModes(KeyProperties.BLOCK_MODE_GCM).setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
                .setUnlockedDeviceRequired(true).build())
            generator.generateKey()
        }
    }
    @Synchronized fun save(token:String) {
        require(token.matches(Regex("^[0-9a-f]{64}$")))
        val cipher=Cipher.getInstance("AES/GCM/NoPadding");cipher.init(Cipher.ENCRYPT_MODE,key())
        val blob=cipher.iv+cipher.doFinal(token.toByteArray())
        prefs.edit().putString(alias,Base64.encodeToString(blob,Base64.NO_WRAP)).commit().also{check(it)}
    }
    @Synchronized fun load():String? {
        val encoded=prefs.getString(alias,null)?:return null
        val blob=Base64.decode(encoded,Base64.NO_WRAP); if(blob.size<13)return null
        val cipher=Cipher.getInstance("AES/GCM/NoPadding");cipher.init(Cipher.DECRYPT_MODE,key(),GCMParameterSpec(128,blob.copyOfRange(0,12)))
        return String(cipher.doFinal(blob.copyOfRange(12,blob.size)),Charsets.UTF_8).also{require(it.matches(Regex("^[0-9a-f]{64}$")))}
    }
    @Synchronized fun clear(){ check(prefs.edit().remove(alias).commit()) }
    // Only encrypted Messenger device metadata and ciphertext retry records.
    // Session tokens have their own strict format and are never passed here.
    @Synchronized internal fun saveDeviceRecord(name:String,value:String?) {
        require(name.matches(Regex("^messenger-[0-9a-f]{64}$")))
        if(value==null){check(prefs.edit().remove(name).commit());return}
        require(value.toByteArray().size<=256*1024)
        val cipher=Cipher.getInstance("AES/GCM/NoPadding");cipher.init(Cipher.ENCRYPT_MODE,key())
        cipher.updateAAD(name.toByteArray(Charsets.UTF_8))
        val blob=cipher.iv+cipher.doFinal(value.toByteArray(Charsets.UTF_8))
        check(prefs.edit().putString(name,Base64.encodeToString(blob,Base64.NO_WRAP)).commit())
    }
    @Synchronized internal fun loadDeviceRecord(name:String):String? {
        require(name.matches(Regex("^messenger-[0-9a-f]{64}$")))
        val blob=Base64.decode(prefs.getString(name,null)?:return null,Base64.NO_WRAP)
        require(blob.size in 29..(256*1024+28))
        val cipher=Cipher.getInstance("AES/GCM/NoPadding")
        cipher.init(Cipher.DECRYPT_MODE,key(),GCMParameterSpec(128,blob.copyOfRange(0,12)))
        cipher.updateAAD(name.toByteArray(Charsets.UTF_8))
        return String(cipher.doFinal(blob.copyOfRange(12,blob.size)),Charsets.UTF_8)
    }
}
