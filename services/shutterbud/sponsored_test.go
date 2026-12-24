package shutterbud

import (
 "bytes"
 "context"
 "image"
 "image/color"
 "image/png"
 "testing"
)

func TestSB11CreativeIntegrity(t *testing.T) {
 makeAsset:=func(c color.Color) SponsoredAsset {
  im:=image.NewRGBA(image.Rect(0,0,40,40));im.Set(0,0,c)
  var b bytes.Buffer;if e:=png.Encode(&b,im);e!=nil{t.Fatal(e)}
  return SponsoredAsset{MIME:"image/png",Alt:"Reviewed local visual",Data:b.Bytes()}
 }
 a,b:=makeAsset(color.Black),makeAsset(color.White)
 policy:="0x"+"1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"
 base:=SponsoredCreative{Kind:"CAROUSEL",Title:"Reviewed visual",Body:"Inert creative",SponsorLabel:"Local sponsor",Policy:policy}
 v,assets,e:=PrepareSponsoredCreative(context.Background(),base,[]SponsoredAsset{a,b})
 if e!=nil||len(v.Frames)!=2||len(assets)!=2{t.Fatal("prepare",e)}
 digest:=SponsoredDigest(v)
 v.Frames[0],v.Frames[1]=v.Frames[1],v.Frames[0]
 if SponsoredDigest(v)==digest{t.Fatal("frame order not committed")}
 base.Kind="PHOTO"
 if _,_,e=PrepareSponsoredCreative(context.Background(),base,[]SponsoredAsset{a});e!=nil{t.Fatal(e)}
 if _,_,e=PrepareSponsoredCreative(context.Background(),base,[]SponsoredAsset{a,b});e==nil{t.Fatal("multiple photo frames accepted")}
 base.Kind="STORY";if _,_,e=PrepareSponsoredCreative(context.Background(),base,[]SponsoredAsset{a,b});e!=nil{t.Fatal(e)}
 base.Kind="REEL";if _,_,e=PrepareSponsoredCreative(context.Background(),base,[]SponsoredAsset{a});e==nil{t.Fatal("image Reel accepted")}
 base.Kind="PHOTO";base.Body="<script>tracking</script>";if _,_,e=PrepareSponsoredCreative(context.Background(),base,[]SponsoredAsset{a});e==nil{t.Fatal("active creative accepted")}
}
