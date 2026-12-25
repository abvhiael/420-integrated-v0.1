package org.integrated420.shutterbud
import androidx.test.core.app.ActivityScenario
import androidx.test.core.app.ApplicationProvider
import androidx.test.ext.junit.runners.AndroidJUnit4
import android.content.Context
import org.junit.Test
import org.junit.Assert.*
import org.junit.runner.RunWith
import java.io.File
import java.util.UUID
@RunWith(AndroidJUnit4::class)
class NativeQualification{
 @Test fun deepLinksAndProof(){val flow=LoginFlow.create();val code=random();assertEquals(code,flow.code("$SCHEME://auth/callback?code=$code&state=${flow.state}"));assertNull(flow.code("$SCHEME://auth/callback?code=$code&state=${random()}"));assertNull(flow.code("$SCHEME://auth/callback?code=$code&state=${flow.state}&state=${flow.state}"));assertTrue(appPage("$ORIGIN/account"));assertFalse(appPage("https://shutterbud.420integrated.org.evil.test/account"));assertFalse(appPage("$ORIGIN/account?token=bad"));assertFalse(validHint(mapOf("event" to "private_update","sender" to "secret")))}
 @Test fun keystoreAndTransferRecovery(){val c=ApplicationProvider.getApplicationContext<Context>();val v=Vault(c,"sb18-test");val f=File(c.noBackupFilesDir,"test-media.enc");try{val raw=ByteArray(524289){(it%251).toByte()};val t=Transfer.create(UUID.randomUUID().toString(),"image/png","A photo","",raw);v.put("transfer",t.json().toString());v.writeMedia(f,raw);assertFalse(f.readBytes().contentEquals(raw));val recovered=Vault(c,"sb18-test");assertEquals(t,Transfer.decode(recovered.get("transfer")!!));assertArrayEquals(raw,recovered.readMedia(f));assertEquals(sha(raw),t.digest);recovered.remove("transfer");assertNull(v.get("transfer"))}finally{v.clear();f.delete()}}
 @Test fun launchNativeWorkspace(){ActivityScenario.launch(MainActivity::class.java).use{it.onActivity{a->assertNotNull(a.web);assertFalse(a.web.settings.allowFileAccess);assertFalse(a.web.settings.domStorageEnabled)}}}
}
