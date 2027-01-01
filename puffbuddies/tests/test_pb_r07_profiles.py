"""PB-R07 actual PostgreSQL/HTTPS profile and private media journey."""
from contextlib import closing
from hashlib import sha256
import base64
import io
from PIL import Image
from puffbuddies.tests.test_pb_r05_postgres import PostgreSQLBackendTests

class ProfileJourney(PostgreSQLBackendTests):
    def test_profile_media_preferences_and_visibility(self):
        self.start_process()
        a,b="alice-token","bob-token"
        p=self.ok("/session",a)["profileId"]
        self.fixture.decisions[p]="ELIGIBLE"
        self.ok("/eligibility",a)
        details={"use_status":"FREQUENT_USER","methods":["VAPE"],"contexts":["SOCIAL"],"boundaries":["NO_INDOOR_SMOKING"],"partner_compatibility":["NO_PREFERENCE"]}
        profile={"displayName":"Alice","intent":"BOTH","about":"Music","prompt":"Tea?","prompt2":"Records","prompt3":"Hiking","pronouns":"she/her","relationshipIntent":"Friendship","lifestyle":"Quiet evenings","interests":"Music and art","coarseArea":"area-a","distanceBand":"LOCAL","discoveryModes":["DATING","BUDDY"],"cannabis":details}
        self.ok("/profile",a,"PUT",{"profile":profile})
        loaded=self.ok("/profile",a)["profile"]
        self.assertFalse(loaded["complete"])
        self.assertEqual(loaded["cannabis"],details)
        self.assertEqual(loaded["interests"],profile["interests"])
        self.assertEqual(self.request("/lifecycle",a,"POST",{"action":"REACTIVATE"})[0],403)
        self.assertEqual(self.request("/profile",a,"PUT",{"profile":dict(profile,exactAddress="private")})[0],403)
        invalid=dict(details,methods=["unapproved"])
        self.assertEqual(self.request("/profile",a,"PUT",{"profile":dict(profile,cannabis=invalid)})[0],403)
        f1=self.photo(a);f2=self.photo(a)
        self.ok("/profile/media",a,"PUT",{"mediaRefs":[f2,f1]})
        self.assertEqual(self.ok("/profile",a)["profile"]["mediaRefs"],[f2,f1])
        self.assertTrue(self.ok("/profile",a)["profile"]["complete"])
        self.ok("/profile/visibility",a,"PUT",{"visibility":"DISCOVERABLE"})
        self.ok("/lifecycle",a,"POST",{"action":"REACTIVATE"})
        q,_=self.onboard(b,"Bob")
        req={"profileId":p,"mediaRef":f1}
        self.assertEqual(self.request("/profile/media/read",b,"POST",req)[0],403)
        self.ok("/profile/visibility",a,"PUT",{"field":"media_refs","visibility":"DISCOVERABLE"})
        public_preview=self.ok("/profile/preview",a,"POST",{"audience":"DISCOVERABLE"})["fields"]
        self.assertEqual(public_preview["media_refs"],[f2,f1])
        self.assertNotIn("pronouns",public_preview)
        other=self.ok("/profile/preview",b,"POST",{"profileId":p})["fields"]
        self.assertNotIn("coarseArea",other)
        self.assertNotIn("cannabis",other)
        self.assertEqual(other["media_refs"],[f2,f1])
        photo=self.ok("/profile/media/read",b,"POST",req)
        self.assertEqual(photo["mime"],"image/jpeg")
        raw=base64.b64decode(photo["data"],validate=True)
        with Image.open(io.BytesIO(raw)) as im:
            self.assertEqual(im.format,"JPEG")
            self.assertFalse(im.getexif())
        self.assertEqual(self.request("/profile/media",b,"PUT",{"mediaRefs":[f1]})[0],403)
        self.ok("/profile/visibility",a,"PUT",{"field":"media_refs","visibility":"MATCHED"})
        self.assertEqual(self.request("/profile/media/read",b,"POST",req)[0],403)
        self.ok("/relationships/action",a,"POST",{"profileId":q,"action":"LIKE"})
        self.assertTrue(self.ok("/relationships/action",b,"POST",{"profileId":p,"action":"LIKE"})["matched"])
        self.assertEqual(self.ok("/profile/media/read",b,"POST",req)["data"],photo["data"])
        self.ok("/profile/media",a,"PUT",{"mediaRefs":[f2]})
        self.assertEqual(self.request("/profile/media/read",a,"POST",req)[0],403)
        self.assertEqual(self.request("/profile/media",a,"PUT",{"mediaRefs":[]})[0],403)
        self.ok("/profile",a,"PUT",{"profile":{"displayName":"Alice updated","intent":"BUDDY"}})
        self.assertEqual(self.ok("/profile",a)["profile"]["interests"],profile["interests"])
        self.stop_process();self.start_process()
        self.assertEqual(self.ok("/profile",a)["profile"]["mediaRefs"],[f2])
        self.assertEqual(self.ok("/profile",a)["profile"]["displayName"],"Alice updated")
        self.ok("/safety/action",a,"POST",{"profileId":q,"action":"BLOCK"})
        self.assertEqual(self.request("/profile/media/read",b,"POST",{"profileId":p,"mediaRef":f2})[0],403)
        self.ok("/lifecycle",a,"POST",{"action":"DELETE_REQUEST"})
        self.assertEqual(self.request("/profile/media/read",a,"POST",{"profileId":p,"mediaRef":f2})[0],403)
        self.stop_process()
        with closing(self.database.store()) as store:
            store.process_deletions();store.process_deletions()
            with store.transaction():
                self.assertEqual(store.db.execute("SELECT COUNT(*) FROM private_media WHERE profile=?",(p,)).fetchone()[0],0)
                self.assertIsNone(store.get("cannabis",p))
        print("PB-R07 actual HTTPS/PostgreSQL profile preferences, private media, visibility, restart and deletion PASS")
