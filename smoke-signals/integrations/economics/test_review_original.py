import unittest
from review_original import fingerprints,reviewed_fields,APP
class ReviewTests(unittest.TestCase):
    def test_common_normalization_and_components(self):
        key=b"a"*32
        a=fingerprints(key,[" café  noir\n"],"",[])
        b=fingerprints(key,["cafe\u0301 noir"],"",[])
        self.assertEqual(a,b)
        self.assertTrue(set(a)&set(fingerprints(key,["café noir","another component"],"",[])))
        self.assertNotEqual(a,fingerprints(b"b"*32,["café noir"],"",[]))
    def test_original_media_cross_type(self):
        key=b"a"*32;sha="ab"*32
        self.assertTrue(set(fingerprints(key,[],"",[sha]))&set(fingerprints(key,["text"],"article",[sha])))
        with self.assertRaises(ValueError):fingerprints(key,[],"",["bad"])
    def test_decision_must_bind_current_source(self):
        snapshot={"source":"0x"+"ab"*32,"evidence":"0x"+"cd"*32,"kind":"POST","publishedAt":1900000,"parts":["substantive original text"],"article":"","originalMediaSHA256":[]}
        decision={"source":snapshot["source"],"evidence":snapshot["evidence"],"originalityReviewed":True,"rightsVerified":True,"moderationClear":True,"substantive":True,"provenanceComplete":True,"reviewReference":"private reviewed case"}
        args=(b"a"*32,"central-account",1000000,"0x"+"01"*20,"0x"+"02"*32,"0x"+"03"*20,2000000)
        v,keys=reviewed_fields(snapshot,decision,*args);self.assertEqual(v[0],APP);self.assertEqual(v[5],args[3]);self.assertTrue(keys)
        decision["rightsVerified"]=False
        with self.assertRaises(ValueError):reviewed_fields(snapshot,decision,*args)
        decision["rightsVerified"]=True;decision["evidence"]="0x"+"ef"*32
        with self.assertRaises(ValueError):reviewed_fields(snapshot,decision,*args)
if __name__=="__main__":unittest.main()
