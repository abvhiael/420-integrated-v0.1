package storage

import (
 "encoding/binary"
 "io"
 "os"
)

// Bounded container inspection: verify video track identity and framed
// media payload, not merely a client MIME string or a magic-byte prefix.
// Codec decoding and content scanning belong to Media processing.
type boxInfo struct{ kind string; data,end uint64 }
func mp4Box(f *os.File,off,end uint64)(boxInfo,error){
 var b boxInfo
 if end-off<8{return b,invalid()}
 var h [16]byte
 if _,e:=f.ReadAt(h[:8],int64(off));e!=nil{return b,invalid()}
 n:=uint64(binary.BigEndian.Uint32(h[:4]));header:=uint64(8)
 if n==1{if end-off<16{return b,invalid()};if _,e:=f.ReadAt(h[8:],int64(off+8));e!=nil{return b,invalid()};n=binary.BigEndian.Uint64(h[8:]);header=16}
 if n==0{n=end-off}
 if n<header||n>end-off{return b,invalid()}
 return boxInfo{string(h[4:8]),off+header,off+n},nil
}
func mp4VideoTrack(f *os.File,b boxInfo,depth int,budget *int)(bool,error){
 found:=false
 for off:=b.data;off<b.end;{
  (*budget)--
  if *budget<0||depth>4{return false,invalid()}
  c,e:=mp4Box(f,off,b.end);if e!=nil{return false,e}
  if depth==0&&c.kind=="trak"||depth==1&&c.kind=="mdia"{
   v,e:=mp4VideoTrack(f,c,depth+1,budget);if e!=nil{return false,e};found=found||v
  }
  if depth==2&&c.kind=="hdlr"{
   var h [12]byte
   if c.end-c.data<12{return false,invalid()}
   if _,e=f.ReadAt(h[:],int64(c.data));e!=nil{return false,invalid()}
   if string(h[8:12])=="vide"{found=true}
  }
  off=c.end
 }
 return found,nil
}
func validateMP4(f *os.File,size uint64)error{
 var ftyp,video,mdat bool;budget:=100000
 for off:=uint64(0);off<size;{
  budget--;if budget<0{return invalid()}
  b,e:=mp4Box(f,off,size);if e!=nil{return e}
  switch b.kind{
  case "ftyp":if off!=0||b.end-b.data<8{return invalid()};ftyp=true
  case "moov":v,e:=mp4VideoTrack(f,b,0,&budget);if e!=nil{return e};video=video||v
  case "mdat":if b.end>b.data{mdat=true}
  }
  off=b.end
 }
 if !ftyp||!video||!mdat{return invalid()}
 _,e:=f.Seek(0,io.SeekStart);return e
}

type ebmlElement struct{ id,data,end uint64; unknown bool }
func ebmlVint(f *os.File,off,end uint64,id bool)(uint64,uint64,bool,error){
 var a [8]byte
 if off>=end{return 0,0,false,invalid()}
 if _,e:=f.ReadAt(a[:1],int64(off));e!=nil||a[0]==0{return 0,0,false,invalid()}
 n:=uint64(1);mask:=byte(0x80)
 for a[0]&mask==0{n++;mask>>=1}
 if n>end-off||id&&n>4{return 0,0,false,invalid()}
 if _,e:=f.ReadAt(a[:n],int64(off));e!=nil{return 0,0,false,invalid()}
 v:=uint64(a[0]);if !id{v&=uint64(mask-1)}
 for i:=uint64(1);i<n;i++{v=v<<8|uint64(a[i])}
 return v,n,!id&&v==(uint64(1)<<(7*n))-1,nil
}
func ebmlRead(f *os.File,off,end uint64)(ebmlElement,error){
 var b ebmlElement
 id,a,_,e:=ebmlVint(f,off,end,true);if e!=nil{return b,e}
 n,k,unknown,e:=ebmlVint(f,off+a,end,false);if e!=nil{return b,e}
 start:=off+a+k
 if unknown{n=end-start}
 if n>end-start{return b,invalid()}
 return ebmlElement{id,start,start+n,unknown},nil
}
func webmVideo(f *os.File,b ebmlElement,depth int,budget *int)(bool,error){
 found:=false
 for off:=b.data;off<b.end;{
  (*budget)--;if *budget<0||depth>2{return false,invalid()}
  c,e:=ebmlRead(f,off,b.end);if e!=nil||c.unknown{return false,invalid()}
  if depth==0&&c.id==0xae{
   v,e:=webmVideo(f,c,depth+1,budget);if e!=nil{return false,e};found=found||v
  }
  if depth==1&&c.id==0x83{
   n:=c.end-c.data;if n<1||n>8{return false,invalid()};var a [8]byte
   if _,e=f.ReadAt(a[8-n:],int64(c.data));e!=nil{return false,invalid()}
   if binary.BigEndian.Uint64(a[:])==1{found=true}
  }
  off=c.end
 }
 return found,nil
}
func validateWebM(f *os.File,size uint64)error{
 header,e:=ebmlRead(f,0,size);if e!=nil||header.id!=0x1a45dfa3||header.unknown||header.end>4096{return invalid()}
 docType:=false;budget:=100000
 for off:=header.data;off<header.end;{
  budget--;if budget<0{return invalid()}
  c,e:=ebmlRead(f,off,header.end);if e!=nil||c.unknown{return invalid()}
  if c.id==0x4282{
   var a [4]byte
   if c.end-c.data!=4{return invalid()};if _,e=f.ReadAt(a[:],int64(c.data));e!=nil||string(a[:])!="webm"{return invalid()};docType=true
  }
  off=c.end
 }
 if !docType{return invalid()}
 seg,e:=ebmlRead(f,header.end,size);if e!=nil||seg.id!=0x18538067||seg.end!=size{return invalid()}
 var video,cluster bool
 for off:=seg.data;off<seg.end;{
  budget--;if budget<0{return invalid()}
  c,e:=ebmlRead(f,off,seg.end);if e!=nil{return e}
  if c.unknown&&c.id!=0x1f43b675{return invalid()}
  if c.id==0x1654ae6b{v,e:=webmVideo(f,c,0,&budget);if e!=nil{return e};video=video||v}
  if c.id==0x1f43b675&&c.end>c.data{cluster=true}
  off=c.end
 }
 if !video||!cluster{return invalid()}
 _,e=f.Seek(0,io.SeekStart);return e
}
