// Package ownerstate implements private single-process owner storage.
// A separate state directory is required for each owner. No public file is used.
package ownerstate

import (
 "bytes"
 "encoding/json"
 "errors"
 "io"
 "os"
 "path/filepath"
 "sync"
 "syscall"
)

type File struct { dir, path string; lock *os.File; mu sync.Mutex; failed bool }

// Open requires an existing operator-created private directory. An exclusive
// process lock prevents two owner instances from independently updating it.
func Open(dir,name string) (*File,error) {
 if dir=="" || filepath.Base(name)!=name || name=="." || name==".." {return nil,errors.New("invalid owner state path")}
 info,e:=os.Lstat(dir);if e!=nil||!info.IsDir()||info.Mode().Perm()!=0700{return nil,errors.New("private owner state directory required")}
 lock,e:=os.OpenFile(filepath.Join(dir,name+".lock"),os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW,0600)
 if e!=nil{return nil,e}
 if e=syscall.Flock(int(lock.Fd()),syscall.LOCK_EX|syscall.LOCK_NB);e!=nil{lock.Close();return nil,errors.New("owner state already locked")}
 return &File{dir:dir,path:filepath.Join(dir,name),lock:lock},nil
}
func (f *File) Close() error {
 f.mu.Lock();defer f.mu.Unlock()
 f.failed=true
 return f.lock.Close()
}
func (f *File) Read(out any) error {
 f.mu.Lock();defer f.mu.Unlock()
 if f.failed{return errors.New("owner state unavailable")}
 file,e:=os.OpenFile(f.path,os.O_RDONLY|syscall.O_NOFOLLOW,0)
 if os.IsNotExist(e){return nil}
 if e!=nil{return e}
 defer file.Close()
 info,e:=file.Stat();if e!=nil||!info.Mode().IsRegular()||info.Mode().Perm()!=0600||info.Size()>16<<20{return errors.New("invalid private owner state file")}
 raw,e:=io.ReadAll(io.LimitReader(file,16<<20+1));if e!=nil||len(raw)>16<<20{return errors.New("owner state unavailable")}
 d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
 if e=d.Decode(out);e!=nil{return e}
 if e=d.Decode(new(any));e!=io.EOF{return errors.New("invalid owner state")}
 return nil
}
func (f *File) Write(in any) error {
 f.mu.Lock();defer f.mu.Unlock()
 if f.failed{return errors.New("owner state unavailable")}
 raw,e:=json.Marshal(in);if e!=nil||len(raw)>16<<20{return errors.New("owner state too large")}
 temp,e:=os.CreateTemp(f.dir,".owner-state-");if e!=nil{return e}
 defer os.Remove(temp.Name())
 if _,e=temp.Write(raw);e!=nil{temp.Close();return e}
 if e=temp.Sync();e!=nil{temp.Close();return e}
 if e=temp.Close();e!=nil{return e}
 if e=os.Rename(temp.Name(),f.path);e!=nil{return e}
 d,e:=os.Open(f.dir);if e!=nil{f.failed=true;return e};defer d.Close()
 if e=d.Sync();e!=nil{f.failed=true;return e}
 return nil
}
