package main

import (
 "context"
 "crypto/sha256"
 "crypto/subtle"
 "encoding/json"
 "errors"
 "flag"
 "io"
 "net"
 "net/http"
 "os"
 "os/signal"
 "path/filepath"
 "syscall"
 "time"

 "github.com/420integrated/420-integrated/indexer/store"
 "github.com/420integrated/420-integrated/media/api"
)

type completeHistoryInput struct {
 ChainID uint64 `json:"chain_id"`
 Network string `json:"network"`
 Height uint64 `json:"height"`
 Hash string `json:"hash"`
 Complete bool `json:"complete"`
 Events []api.MediaProjectionEvent `json:"events"`
}
const historyInputLimit = 2 << 20
const indexSnapshotLimit = 128 << 20
var historyErr=errors.New("trusted Media history input or canonical Indexer unavailable")

// Only operator-provisioned absolute paths to the existing canonical Indexer
// snapshot are accepted. Open fresh on every request; never mutate the index.
func openHistoryIndexer(path string)(*store.FileStore,error){
 if !filepath.IsAbs(path){return nil,historyErr}
 st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Size()>indexSnapshotLimit||st.Mode().Perm()&0022!=0{return nil,historyErr}
 return store.NewFileStore(path)
}
func readHistoryInput(path string)(completeHistoryInput,error){
 var input completeHistoryInput
 if !filepath.IsAbs(path){return input,historyErr}
 st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Size()>historyInputLimit||st.Mode().Perm()&0022!=0{return input,historyErr}
 f,e:=os.Open(path);if e!=nil{return input,e};defer f.Close()
 d:=json.NewDecoder(io.LimitReader(f,historyInputLimit+1));d.DisallowUnknownFields()
 if e=d.Decode(&input);e!=nil{return input,historyErr}
 var extra any;if d.Decode(&extra)!=io.EOF||!input.Complete||input.Events==nil{return input,historyErr}
 return input,nil
}
func recordHistory(indexPath,journalPath,inputPath string,chain uint64,network string)error{
 input,e:=readHistoryInput(inputPath);if e!=nil||input.ChainID!=chain||input.Network!=network{return historyErr}
 index,e:=openHistoryIndexer(indexPath);if e!=nil{return e};defer index.Close()
 journal,e:=api.NewMediaHistoryJournal(journalPath,chain,network);if e!=nil{return e}
 return journal.ImportIndexedBlock(context.Background(),index,input.Height,input.Hash,input.Events)
}
func historyFileHandler(indexPath,journalPath string,chain uint64,network,token string)(http.Handler,error){
 // Validate configuration once. Each request gets an immutable fresh
 // snapshot from the authoritative Indexer's atomic file replacement.
 ix,e:=openHistoryIndexer(indexPath);if e!=nil{return nil,e}
 journal,e:=api.NewMediaHistoryJournal(journalPath,chain,network);if e!=nil{ix.Close();return nil,e}
 _,e=api.JournalProjectionHandler(ix,journal,token);ix.Close();if e!=nil{return nil,e}
 slots:=make(chan struct{},2)
 expected:=sha256.Sum256([]byte("Bearer "+token))
 // Keep immutable snapshot opens bounded and avoid reading the whole Indexer
 // for malformed/unauthenticated requests.
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Method!="GET"|| (r.URL.Path!="/v1/projection/checkpoint"&&r.URL.Path!="/v1/projection/blocks"){http.NotFound(w,r);return}
  provided:=sha256.Sum256([]byte(r.Header.Get("Authorization")))
  if subtle.ConstantTimeCompare(provided[:],expected[:])!=1||len(r.Header.Values("Authorization"))!=1||r.Header.Get("Origin")!=""||r.Header.Get("Cookie")!=""{w.Header().Set("Content-Type","application/json");w.WriteHeader(401);io.WriteString(w,"{\"version\":\"v1\",\"error\":{\"code\":\"unauthorized\",\"message\":\"projection credential required\"}}");return}
  select{case slots<-struct{}{}:defer func(){<-slots}();default:http.Error(w,"history unavailable",503);return}
  index,e:=openHistoryIndexer(indexPath)
  if e!=nil{http.Error(w,"history unavailable",503);return};defer index.Close()
  handler,e:=api.JournalProjectionHandler(index,journal,token);if e!=nil{http.Error(w,"history unavailable",503);return}
  handler.ServeHTTP(w,r)
 }),nil
}
func projectionHistory(args []string)error{
 if len(args)<1{return historyErr}
 mode:=args[0];f:=flag.NewFlagSet("projection-history "+mode,flag.ContinueOnError)
 index:=f.String("indexer-file","","existing canonical Indexer snapshot")
 journal:=f.String("journal-dir","","owner-only history directory")
 chain:=f.Uint64("chain-id",0,"exact chain identity")
 network:=f.String("network","","exact network identity")
 input:=f.String("input","","trusted complete owner transition record")
 bind:=f.String("bind","127.0.0.1:8421","private listener")
 if e:=f.Parse(args[1:]);e!=nil||f.NArg()!=0||*chain==0||*network==""{return historyErr}
 if mode=="record"{return recordHistory(*index,*journal,*input,*chain,*network)}
 if mode!="serve"||*input!=""{return historyErr}
 host,port,e:=net.SplitHostPort(*bind);if e!=nil||host!="127.0.0.1"||port==""||port=="0"{return historyErr}
 handler,e:=historyFileHandler(*index,*journal,*chain,*network,os.Getenv("MEDIA_HISTORY_TOKEN"));if e!=nil{return e}
 server:=&http.Server{Addr:*bind,Handler:handler,ReadHeaderTimeout:3*time.Second,ReadTimeout:5*time.Second,WriteTimeout:12*time.Second,IdleTimeout:5*time.Second,MaxHeaderBytes:16<<10}
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop()
 done:=make(chan error,1);go func(){done<-server.ListenAndServe()}()
 select{case e=<-done:if errors.Is(e,http.ErrServerClosed){return nil};return e
 case <-ctx.Done():shutdown,cancel:=context.WithTimeout(context.Background(),15*time.Second);defer cancel();return server.Shutdown(shutdown)}
}
