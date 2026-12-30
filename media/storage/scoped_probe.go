package storage

import (
 "encoding/binary"
 "io"
 "os"
)

// Validate top-level ISO BMFF framing without loading the media into memory.
// This is admission validation, not codec decode or malware scanning.
func validateMP4(f *os.File,size uint64)error{
 var offset uint64;var ftyp,moov,mdat bool
 for boxes:=0;offset<size;boxes++{
  if boxes>=100000||size-offset<8{return invalid()}
  var h [16]byte
  if _,e:=f.ReadAt(h[:8],int64(offset));e!=nil{return invalid()}
  n:=uint64(binary.BigEndian.Uint32(h[:4]));header:=uint64(8)
  if n==1{if size-offset<16{return invalid()};if _,e:=f.ReadAt(h[8:],int64(offset+8));e!=nil{return invalid()};n=binary.BigEndian.Uint64(h[8:]);header=16}
  if n==0{n=size-offset}
  if n<header||n>size-offset{return invalid()}
  switch string(h[4:8]){
  case "ftyp":if offset!=0||n<header+8{return invalid()};ftyp=true
  case "moov":if n<=header{return invalid()};moov=true
  case "mdat":if n<=header{return invalid()};mdat=true
  }
  offset+=n
 }
 if !ftyp||!moov||!mdat{return invalid()}
 _,e:=f.Seek(0,io.SeekStart);return e
}
