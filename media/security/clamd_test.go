package security

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDT09ClamdStreamsExactBytesAndFailsClosed(t *testing.T) {
	for _,tc:=range []struct{name,reply string;wrongDigest bool;want error}{
		{"clean","stream: OK",false,nil},
		{"infected","stream: fixture FOUND",false,ErrContentQuarantined},
		{"unknown","stream: ERROR",false,ErrScannerUnavailable},
		{"changed","stream: OK",true,ErrInvalidMedia},
	}{
		t.Run(tc.name,func(t *testing.T){
			// A local protocol server exercises the real socket/framing path,
			// not a claim that a production signature database is installed.
			socket:=filepath.Join(t.TempDir(),"s")
			listener,err:=net.Listen("unix",socket)
			if err!=nil{t.Fatal(err)}
			defer listener.Close()
			data:=[]byte("exact media input")
			received:=make(chan []byte,1)
			go func(){
				conn,e:=listener.Accept();if e!=nil{return};defer conn.Close()
				_ = conn.SetDeadline(time.Now().Add(2*time.Second))
				rd:=bufio.NewReader(conn)
				cmd,e:=rd.ReadString(0);if e!=nil||cmd!="zINSTREAM\x00"{return}
				var out bytes.Buffer
				for{
					var n uint32
					if binary.Read(rd,binary.BigEndian,&n)!=nil{return}
					if n==0{break}
					if n>32768{return}
					if _,e=io.CopyN(&out,rd,int64(n));e!=nil{return}
				}
				received<-out.Bytes()
				_,_=io.WriteString(conn,tc.reply+"\x00")
			}()
			scanner,err:=NewClamdScanner(socket,"owner-clamd",func(context.Context,string)(io.ReadCloser,error){
				return io.NopCloser(bytes.NewReader(data)),nil
			},1024,time.Second)
			if err!=nil{t.Fatal(err)}
			sum:=sha256.Sum256(data);digest:=hex.EncodeToString(sum[:])
			if tc.wrongDigest{digest=strings.Repeat("0",64)}
			gate:=QuarantineGate{Scanner:scanner}
			res,err:=gate.Inspect(context.Background(),Inspection{AssetID:"a",MimeType:"video/mp4",SourceRef:"opaque",SizeBytes:uint64(len(data)),SHA256:digest})
			if !errors.Is(err,tc.want){t.Fatalf("got %v want %v",err,tc.want)}
			if !tc.wrongDigest {
				select{case got:=<-received:if !bytes.Equal(got,data){t.Fatal("scanner bytes changed")};case <-time.After(time.Second):t.Fatal("no scanner stream")}
			}
			if tc.want==nil && (res.Verdict!=ScanClean||res.ScannerID!="owner-clamd"){t.Fatal("missing scan identity")}
		})
	}
}

func TestDT09MalformedDigestCannotReachScanner(t *testing.T){
	gate:=QuarantineGate{}
	_,err:=gate.Inspect(context.Background(),Inspection{AssetID:"a",MimeType:"video/mp4",SourceRef:"opaque",SizeBytes:1,SHA256:strings.Repeat("z",64)})
	if !errors.Is(err,ErrInvalidMedia){t.Fatalf("unexpected %v",err)}
}
