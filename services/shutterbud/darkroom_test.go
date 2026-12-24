package shutterbud

import(
 "bytes"
 "context"
 "image"
 "image/color"
 "image/png"
 "testing"
)
func drTestPhoto(t *testing.T)[]byte{
 t.Helper();im:=image.NewNRGBA(image.Rect(0,0,160,120))
 for y:=0;y<120;y++{for x:=0;x<160;x++{im.SetNRGBA(x,y,color.NRGBA{uint8(x),uint8(y*2),uint8(220-x),255})}}
 var b bytes.Buffer;if e:=png.Encode(&b,im);e!=nil{t.Fatal(e)};return b.Bytes()
}
func TestSB13ImageFidelity(t *testing.T){
 ctx:=context.Background();original:=drTestPhoto(t);hash:=digestVisual(original);r:=DarkroomDefault(0)
 unchanged,e:=darkroomImage(ctx,original,r);if e!=nil||!bytes.Equal(unchanged,original){t.Fatal("identity",e)}
 r.CropX=2500;r.CropY=2500;r.CropWidth=5000;r.CropHeight=5000;r.Rotation=90
 b,e:=darkroomImage(ctx,original,r);if e!=nil{t.Fatal(e)};im,e:=png.Decode(bytes.NewReader(b));if e!=nil{t.Fatal(e)}
 if im.Bounds().Dx()!=60||im.Bounds().Dy()!=80{t.Fatal("geometry",im.Bounds())}
 src,_:=png.Decode(bytes.NewReader(original));if color.NRGBAModel.Convert(im.At(59,0))!=color.NRGBAModel.Convert(src.At(40,30))||color.NRGBAModel.Convert(im.At(0,79))!=color.NRGBAModel.Convert(src.At(119,89)){t.Fatal("rotated crop pixels")}
 for _,rotation:=range []int{180,270}{r.Rotation=rotation;if _,e=darkroomImage(ctx,original,r);e!=nil{t.Fatal(rotation,e)}}
 for _,preset:=range []string{"amber-1970","faded-print","silver","chrome"}{r=DarkroomDefault(0);r.Preset=preset;b,e=darkroomImage(ctx,original,r);if e!=nil||bytes.Equal(b,original){t.Fatal(preset,e)}}
 for _,field:=range []func(*DarkroomRecipe){func(v *DarkroomRecipe){v.Exposure=100},func(v *DarkroomRecipe){v.Contrast=45},func(v *DarkroomRecipe){v.Saturation=-100},func(v *DarkroomRecipe){v.Grain=80},func(v *DarkroomRecipe){v.Warmth=55},func(v *DarkroomRecipe){v.Tint=35},func(v *DarkroomRecipe){v.Monochrome=true},func(v *DarkroomRecipe){v.Frame="white"},func(v *DarkroomRecipe){v.Frame="black"},func(v *DarkroomRecipe){v.Frame="film"},func(v *DarkroomRecipe){v.Frame="instant"},func(v *DarkroomRecipe){v.Watermark="SB";v.Attribution="PHOTO BY AP"}}{
  r=DarkroomDefault(0);field(&r);a,e:=darkroomImage(ctx,original,r);if e!=nil||bytes.Equal(a,original){t.Fatal("control did not render",r,e)};b,e:=darkroomImage(ctx,original,r);if e!=nil||!bytes.Equal(a,b){t.Fatal("non-deterministic result",r,e)}
 }
 r=DarkroomDefault(0);r.Monochrome=true;b,e=darkroomImage(ctx,original,r);if e!=nil{t.Fatal(e)};im,_=png.Decode(bytes.NewReader(b));c:=color.NRGBAModel.Convert(im.At(80,60)).(color.NRGBA);if c.R!=c.G||c.G!=c.B{t.Fatal("monochrome",c)}
 if digestVisual(original)!=hash{t.Fatal("source mutated")};b,e=darkroomImage(ctx,original,DarkroomDefault(0));if e!=nil||!bytes.Equal(b,original){t.Fatal("reset",e)}
}
func TestSB13BoundsAndCaptionIsolation(t *testing.T){
 src:=drTestPhoto(t);ctx:=context.Background()
 for _,f:=range []func(*DarkroomRecipe){func(r *DarkroomRecipe){r.CropX=9999;r.CropWidth=2},func(r *DarkroomRecipe){r.Rotation=45},func(r *DarkroomRecipe){r.Exposure=201},func(r *DarkroomRecipe){r.Grain=101},func(r *DarkroomRecipe){r.Frame="../../etc/passwd"},func(r *DarkroomRecipe){r.Preset="http://example.org"},func(r *DarkroomRecipe){r.Watermark="<script>"},func(r *DarkroomRecipe){r.StartMS=1}}{
  r:=DarkroomDefault(0);f(&r);if _,e:=darkroomImage(ctx,src,r);e==nil{t.Fatal("invalid recipe accepted",r)}
 }
 r:=DarkroomDefault(0);r.Grain=20;if _,e:=darkroomImage(ctx,[]byte("not a png"),r);e==nil{t.Fatal("invalid image accepted")}
 cancelled,stop:=context.WithCancel(ctx);stop();if _,e:=darkroomImage(cancelled,src,r);e==nil{t.Fatal("cancellation ignored")}
 v:=DarkroomDefault(4000);v.StartMS=1000;v.EndMS=3000;v.CoverMS=2000;if !v.valid(4000){t.Fatal("valid trim rejected")}
 v.CoverMS=3000;if v.valid(4000){t.Fatal("cover outside trim accepted")};v.CoverMS=2000;v.Frame="film";if v.valid(4000){t.Fatal("photo filter on video accepted")}
 c,e:=drCaptions("WEBVTT\n\n00:00.000 --> 00:02.000\nFirst\n\n00:02.000 --> 00:04.000\nSecond\n",1000,3000,2000)
 if e!=nil||c!="WEBVTT\n\n00:00.000 --> 00:01.000\nFirst\n\n00:01.000 --> 00:02.000\nSecond\n"{t.Fatal("caption rebasing",c,e)}
 if _,e=drCaptions("WEBVTT\n\n00:00.000 --> 00:00.500\nFirst\n",1000,3000,2000);e==nil{t.Fatal("empty caption track accepted")}
}
