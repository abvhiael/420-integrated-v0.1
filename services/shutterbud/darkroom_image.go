package shutterbud

import (
 "bytes"
 "context"
 "image"
 "image/color"
 "image/draw"
 "image/png"
 "math"
 "strings"
)

type DarkroomRecipe struct {
 CropX int `json:"cropX"`
 CropY int `json:"cropY"`
 CropWidth int `json:"cropWidth"`
 CropHeight int `json:"cropHeight"`
 Rotation int `json:"rotation"`
 Exposure int `json:"exposure"`
 Contrast int `json:"contrast"`
 Saturation int `json:"saturation"`
 Grain int `json:"grain"`
 Warmth int `json:"warmth"`
 Tint int `json:"tint"`
 Monochrome bool `json:"monochrome"`
 Preset string `json:"preset"`
 Frame string `json:"frame"`
 Watermark string `json:"watermark"`
 Attribution string `json:"attribution"`
 WatermarkOpacity int `json:"watermarkOpacity"`
 WatermarkPosition string `json:"watermarkPosition"`
 StartMS int `json:"startMs"`
 EndMS int `json:"endMs"`
 CoverMS int `json:"coverMs"`
}
func DarkroomDefault(duration int) DarkroomRecipe {
 return DarkroomRecipe{CropWidth:10000,CropHeight:10000,Preset:"neutral",Frame:"none",WatermarkOpacity:75,WatermarkPosition:"bottom-right",EndMS:duration}
}
func drRange(v,lo,hi int)bool{return v>=lo&&v<=hi}
func drEnum(v string,values ...string)bool{for _,x:=range values{if v==x{return true}};return false}
const drGlyphs="ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 .-@_/:"
func drText(s string)bool{
 if len(s)>40||strings.TrimSpace(s)!=s{return false}
 for _,r:=range strings.ToUpper(s){if r>127||!strings.ContainsRune(drGlyphs,r){return false}}
 return true
}
func (r DarkroomRecipe) valid(duration int)bool{
 if !drRange(r.CropX,0,9999)||!drRange(r.CropY,0,9999)||!drRange(r.CropWidth,1,10000)||!drRange(r.CropHeight,1,10000)||r.CropX+r.CropWidth>10000||r.CropY+r.CropHeight>10000{return false}
 if r.Rotation!=0&&r.Rotation!=90&&r.Rotation!=180&&r.Rotation!=270{return false}
 if !drRange(r.Exposure,-200,200)||!drRange(r.Contrast,-100,100)||!drRange(r.Saturation,-100,100)||!drRange(r.Grain,0,100)||!drRange(r.Warmth,-100,100)||!drRange(r.Tint,-100,100)||!drRange(r.WatermarkOpacity,10,100)||!drText(r.Watermark)||!drText(r.Attribution){return false}
 if !drEnum(r.Preset,"neutral","amber-1970","faded-print","silver","chrome")||!drEnum(r.Frame,"none","white","black","instant","film")||!drEnum(r.WatermarkPosition,"top-left","top-right","bottom-left","bottom-right"){return false}
 if duration==0{return r.StartMS==0&&r.EndMS==0&&r.CoverMS==0}
 defaults:=DarkroomDefault(duration);defaults.StartMS=r.StartMS;defaults.EndMS=r.EndMS;defaults.CoverMS=r.CoverMS
 return r==defaults&&r.StartMS>=0&&r.EndMS<=duration&&r.EndMS-r.StartMS>=1000&&r.CoverMS>=r.StartMS&&r.CoverMS<r.EndMS
}
func drClamp(v float64)uint8{return uint8(math.Round(math.Max(0,math.Min(255,v))))}
func drNoise(x,y int)float64{
 // Coordinate-stable grain: no random state, no cumulative degradation.
 z:=uint32(x+1)*0x9e3779b1^uint32(y+1)*0x85ebca6b
 z^=z>>16;z*=0x7feb352d;z^=z>>15;z*=0x846ca68b;z^=z>>16
 return (float64(z&65535)/32767.5)-1
}
func drPixel(c color.NRGBA,r DarkroomRecipe,x,y int)color.NRGBA{
 exposure,contrast,saturation,warmth,tint,grain:=float64(r.Exposure),float64(r.Contrast),float64(r.Saturation),float64(r.Warmth),float64(r.Tint),float64(r.Grain)
 fade:=0.0;mono:=r.Monochrome
 switch r.Preset{case "amber-1970":warmth+=32;contrast-=8;saturation-=18;grain+=15;fade=8
 case "faded-print":contrast-=20;saturation-=30;warmth+=12;grain+=10;fade=22
 case "silver":mono=true;contrast+=22;grain+=24
 case "chrome":contrast+=20;saturation+=22;warmth-=8;grain+=6}
 gain:=math.Pow(2,exposure/100);k:=math.Max(0,1+contrast/100);sat:=math.Max(0,1+saturation/100)
 red,green,blue:=float64(c.R)*gain,float64(c.G)*gain,float64(c.B)*gain
 red=(red-127.5)*k+127.5;green=(green-127.5)*k+127.5;blue=(blue-127.5)*k+127.5
 luma:=0.2126*red+0.7152*green+0.0722*blue
 if mono{red=luma;green=luma;blue=luma}else{red=luma+(red-luma)*sat+warmth*.45+tint*.18;green=luma+(green-luma)*sat-tint*.32;blue=luma+(blue-luma)*sat-warmth*.45+tint*.18}
 n:=drNoise(x,y)*math.Min(100,grain)*.32
 return color.NRGBA{drClamp(red+n+fade*(1-red/255)),drClamp(green+n+fade*(1-green/255)),drClamp(blue+n+fade*(1-blue/255)),c.A}
}
// Fixed bitmap font. No filesystem font access, markup, user-provided font or decoder.
var drFont=map[byte][7]uint8{
 'A':{14,17,17,31,17,17,17},'B':{30,17,17,30,17,17,30},'C':{14,17,16,16,16,17,14},'D':{30,17,17,17,17,17,30},'E':{31,16,16,30,16,16,31},'F':{31,16,16,30,16,16,16},'G':{14,17,16,23,17,17,15},'H':{17,17,17,31,17,17,17},'I':{31,4,4,4,4,4,31},'J':{7,2,2,2,18,18,12},'K':{17,18,20,24,20,18,17},'L':{16,16,16,16,16,16,31},'M':{17,27,21,21,17,17,17},'N':{17,25,21,19,17,17,17},'O':{14,17,17,17,17,17,14},'P':{30,17,17,30,16,16,16},'Q':{14,17,17,17,21,18,13},'R':{30,17,17,30,20,18,17},'S':{15,16,16,14,1,1,30},'T':{31,4,4,4,4,4,4},'U':{17,17,17,17,17,17,14},'V':{17,17,17,17,17,10,4},'W':{17,17,17,21,21,21,10},'X':{17,17,10,4,10,17,17},'Y':{17,17,10,4,4,4,4},'Z':{31,1,2,4,8,16,31},
 '0':{14,17,19,21,25,17,14},'1':{4,12,4,4,4,4,14},'2':{14,17,1,2,4,8,31},'3':{30,1,1,14,1,1,30},'4':{2,6,10,18,31,2,2},'5':{31,16,16,30,1,1,30},'6':{14,16,16,30,17,17,14},'7':{31,1,2,4,8,8,8},'8':{14,17,17,14,17,17,14},'9':{14,17,17,15,1,1,14},'.':{0,0,0,0,0,12,12},'-':{0,0,0,31,0,0,0},'@':{14,17,23,21,23,16,14},'_':{0,0,0,0,0,0,31},'/':{1,2,2,4,8,8,16},':':{0,4,4,0,4,4,0},
}
func drMark(dst *image.NRGBA,r DarkroomRecipe)error{
 lines:=[]string{};for _,v:=range []string{r.Watermark,r.Attribution}{if v!=""{lines=append(lines,strings.ToUpper(v))}}
 if len(lines)==0{return nil}
 longest:=0;for _,s:=range lines{if len(s)>longest{longest=len(s)}}
 w,h:=dst.Bounds().Dx(),dst.Bounds().Dy()
 scale:=w/240;if scale<1{scale=1};if scale>5{scale=5}
 for scale>1&&(longest*6*scale+4*scale>w||len(lines)*9*scale+4*scale>h){scale--}
 bw,bh:=(longest*6+4)*scale,(len(lines)*9+4)*scale
 if bw>w||bh>h{return ErrInvalid}
 x,y:=0,0;if strings.HasSuffix(r.WatermarkPosition,"right"){x=w-bw};if strings.HasPrefix(r.WatermarkPosition,"bottom"){y=h-bh}
 alpha:=uint8(r.WatermarkOpacity*255/100)
 draw.Draw(dst,image.Rect(x,y,x+bw,y+bh),image.NewUniform(color.NRGBA{A:alpha/2}),image.Point{},draw.Over)
 white:=image.NewUniform(color.NRGBA{R:255,G:255,B:255,A:alpha})
 for row,s:=range lines{for col,c:=range []byte(s){glyph:=drFont[c];for gy,bits:=range glyph{for gx:=0;gx<5;gx++{if bits&(1<<uint(4-gx))!=0{px:=x+(2+col*6+gx)*scale;py:=y+(2+row*9+gy)*scale;draw.Draw(dst,image.Rect(px,py,px+scale,py+scale),white,image.Point{},draw.Over)}}}}}
 return nil
}
func darkroomImage(ctx context.Context,base []byte,r DarkroomRecipe)([]byte,error){
 if !r.valid(0){return nil,ErrInvalid};if r==DarkroomDefault(0){return append([]byte(nil),base...),nil}
 cfg,e:=png.DecodeConfig(bytes.NewReader(base));if e!=nil||cfg.Width<1||cfg.Height<1||cfg.Width>1600||cfg.Height>1600||cfg.Width*cfg.Height>1600000{return nil,ErrInvalid}
 src,e:=png.Decode(bytes.NewReader(base));if e!=nil{return nil,ErrInvalid}
 x0,y0:=cfg.Width*r.CropX/10000,cfg.Height*r.CropY/10000
 x1,y1:=(cfg.Width*(r.CropX+r.CropWidth)+9999)/10000,(cfg.Height*(r.CropY+r.CropHeight)+9999)/10000
 cw,ch:=x1-x0,y1-y0;w,h:=cw,ch;if r.Rotation==90||r.Rotation==270{w,h=ch,cw}
 // Frames are inset, so existing bounded output dimensions never increase.
 dst:=image.NewNRGBA(image.Rect(0,0,w,h))
 for y:=0;y<ch;y++{if ctx.Err()!=nil{return nil,ctx.Err()};for x:=0;x<cw;x++{
  dx,dy:=x,y;switch r.Rotation{case 90:dx,dy=ch-1-y,x;case 180:dx,dy=cw-1-x,ch-1-y;case 270:dx,dy=y,cw-1-x}
  c:=color.NRGBAModel.Convert(src.At(x0+x,y0+y)).(color.NRGBA)
  dst.SetNRGBA(dx,dy,drPixel(c,r,x0+x,y0+y))
 }}
 if r.Frame!="none"{
  pad:=w;if h<pad{pad=h};pad/=20;if pad<1{pad=1}
  bottom:=pad;ink:=color.NRGBA{245,240,225,255}
  switch r.Frame{case "black":ink=color.NRGBA{20,20,20,255};case "instant":bottom=pad*3;case "film":ink=color.NRGBA{25,23,20,255}}
  fill:=image.NewUniform(ink);for _,rect:=range []image.Rectangle{image.Rect(0,0,w,pad),image.Rect(0,h-bottom,w,h),image.Rect(0,0,pad,h),image.Rect(w-pad,0,w,h)}{draw.Draw(dst,rect,fill,image.Point{},draw.Src)}
  if r.Frame=="film"&&pad>=4{for x:=pad;x<w-pad;x+=pad*2{for _,y:=range []int{pad/4,h-pad+pad/4}{draw.Draw(dst,image.Rect(x,y,x+pad/2,y+pad/2),image.NewUniform(color.NRGBA{236,220,192,255}),image.Point{},draw.Src)}}}
 }
 if e=drMark(dst,r);e!=nil{return nil,e}
 var out limitedBuffer;out.max=maxImage
 if e=png.Encode(&out,dst);e!=nil{return nil,ErrInvalid};return out.Bytes(),nil
}
