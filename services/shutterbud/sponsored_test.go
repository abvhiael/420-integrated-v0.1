package shutterbud

import (
 "bytes"
 "context"
 "image"
 "image/color"
 "image/png"
 "testing"
 "os"
 "os/exec"
 "path/filepath"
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

func TestSB11ReelAndMixedStory(t *testing.T){
 path:=filepath.Join(t.TempDir(),"vertical.webm")
 gen:=exec.Command("ffmpeg","-nostdin","-v","error","-f","lavfi","-i","color=c=blue:s=80x144:r=15","-t","2","-c:v","libvpx","-threads","1","-an","-f","webm",path)
 if out,e:=gen.CombinedOutput();e!=nil{t.Fatal(e,string(out))}
 clip,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
 a:=SponsoredAsset{MIME:"video/webm",Alt:"Blue frame",Captions:"WEBVTT\n\n00:00.000 --> 00:01.000\nBlue frame\n",Data:clip}
 v:=SponsoredCreative{Kind:"REEL",Title:"Reviewed video",Body:"Inert creative",SponsorLabel:"Local sponsor",Policy:"0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"}
 prepared,assets,e:=PrepareSponsoredCreative(context.Background(),v,[]SponsoredAsset{a});if e!=nil||len(assets)!=1||len(prepared.Frames)!=1{t.Fatal("Reel preparation",e)}
 var b bytes.Buffer;if e=png.Encode(&b,image.NewRGBA(image.Rect(0,0,40,40)));e!=nil{t.Fatal(e)}
 v.Kind="STORY";if _,_,e=PrepareSponsoredCreative(context.Background(),v,[]SponsoredAsset{{MIME:"image/png",Alt:"Still frame",Data:b.Bytes()},a});e!=nil{t.Fatal("mixed story",e)}
 a.Captions="invalid";v.Kind="REEL";if _,_,e=PrepareSponsoredCreative(context.Background(),v,[]SponsoredAsset{a});e==nil{t.Fatal("invalid captions accepted")}
}
