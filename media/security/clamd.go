package security

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"io"
	"net"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// SourceOpener resolves a Media-owner-authorized opaque source reference.
// It must never resolve a requester-selected URL or arbitrary host path.
type SourceOpener func(context.Context, string) (io.ReadCloser, error)

// ClamdScanner streams exact bytes to an operator-local ClamAV daemon.
// No untrusted filenames, signatures, scanner text or credentials are logged.
type ClamdScanner struct {
	socket string
	id string
	open SourceOpener
	maxBytes uint64
	timeout time.Duration
}

func NewClamdScanner(socket, id string, open SourceOpener, maxBytes uint64, timeout time.Duration) (*ClamdScanner,error) {
	if !filepath.IsAbs(socket) || len(socket)>100 || strings.ContainsRune(socket,0) ||
		strings.TrimSpace(id)=="" || len(id)>128 || open==nil ||
		maxBytes==0 || maxBytes>8<<30 || timeout<=0 || timeout>5*time.Minute {
		return nil,ErrScannerUnavailable
	}
	return &ClamdScanner{socket:socket,id:id,open:open,maxBytes:maxBytes,timeout:timeout},nil
}

func (s *ClamdScanner) Scan(parent context.Context, item Inspection) (ScanResult,error) {
	if s==nil { return ScanResult{},ErrScannerUnavailable }
	want,err:=hex.DecodeString(item.SHA256)
	if err!=nil || len(want)!=sha256.Size || item.SizeBytes==0 ||
		item.SizeBytes>s.maxBytes || strings.TrimSpace(item.AssetID)=="" || strings.TrimSpace(item.SourceRef)=="" {
		return ScanResult{},ErrInvalidMedia
	}
	ctx,cancel:=context.WithTimeout(parent,s.timeout);defer cancel()
	if err=ctx.Err();err!=nil{return ScanResult{},err}
	source,err:=s.open(ctx,item.SourceRef)
	if err!=nil||source==nil{return ScanResult{},ErrScannerUnavailable}
	var closeOnce sync.Once
	closeSource:=func(){closeOnce.Do(func(){_ = source.Close()})}
	defer closeSource()
	stopSource:=context.AfterFunc(ctx,closeSource);defer stopSource()
	conn,err:=(&net.Dialer{}).DialContext(ctx,"unix",s.socket)
	if err!=nil{return ScanResult{},ErrScannerUnavailable}
	defer conn.Close()
	stopConn:=context.AfterFunc(ctx,func(){_ = conn.Close()});defer stopConn()
	deadline,_:=ctx.Deadline()
	if err=conn.SetDeadline(deadline);err!=nil{return ScanResult{},ErrScannerUnavailable}
	write:=func(p []byte)error{
		for len(p)>0 {
			n,e:=conn.Write(p)
			if e!=nil||n<=0{return ErrScannerUnavailable}
			p=p[n:]
		}
		return nil
	}
	if err=write([]byte("zINSTREAM\x00"));err!=nil{return ScanResult{},err}
	hash:=sha256.New()
	var total uint64
	buf:=make([]byte,32<<10)
	var frame [4]byte
	limited:=io.LimitReader(source,int64(item.SizeBytes)+1)
	for {
		if err=ctx.Err();err!=nil{return ScanResult{},err}
		n,e:=limited.Read(buf)
		if n>0 {
			total+=uint64(n)
			if total>item.SizeBytes{return ScanResult{},ErrInvalidMedia}
			_,_=hash.Write(buf[:n])
			binary.BigEndian.PutUint32(frame[:],uint32(n))
			if write(frame[:])!=nil||write(buf[:n])!=nil{return ScanResult{},ErrScannerUnavailable}
		}
		if e==io.EOF{break}
		if e!=nil||n==0{return ScanResult{},ErrScannerUnavailable}
	}
	if total!=item.SizeBytes||!strings.EqualFold(hex.EncodeToString(hash.Sum(nil)),item.SHA256){
		return ScanResult{},ErrInvalidMedia
	}
	if err=write([]byte{0,0,0,0});err!=nil{return ScanResult{},err}
	reply,err:=bufio.NewReaderSize(conn,1024).ReadSlice(0)
	if err!=nil||ctx.Err()!=nil{return ScanResult{},ErrScannerUnavailable}
	line:=strings.TrimSuffix(string(reply),"\x00")
	switch {
	case line=="stream: OK":
		return ScanResult{Verdict:ScanClean,ScannerID:s.id},nil
	case strings.HasPrefix(line,"stream: ")&&strings.HasSuffix(line," FOUND"):
		return ScanResult{Verdict:ScanQuarantine,ScannerID:s.id,Reason:"content scanner detected unsafe content"},nil
	default:
		return ScanResult{},ErrScannerUnavailable
	}
}

var _ Scanner=(*ClamdScanner)(nil)
