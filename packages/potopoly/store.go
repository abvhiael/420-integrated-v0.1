package potopoly

import (
 "encoding/json"
 "errors"
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "strings"
)

// VersionStore is an authoritative local durable adapter. A successful command
// publishes one immutable sequence file using an atomic no-replace hard link.
// Independent processes on the same local filesystem race on the same name;
// exactly one wins. A failed/uncertain write must be resolved by loading state.
// This adapter assumes an authenticated caller and a trusted private directory.
type VersionStore struct{root string}
type versionRecord struct{
 State State `json:"state"`
 Command *Command `json:"command"`
 Seed uint32 `json:"seed"`
}
func OpenVersionStore(root string)(*VersionStore,error){
 if root==""{return nil,errors.New("STORE")};p,e:=filepath.Abs(root);if e!=nil{return nil,e};if e=os.MkdirAll(p,0700);e!=nil{return nil,e};return &VersionStore{root:p},nil
}
func(v *VersionStore)dir(id string)(string,error){if !validMatchID(id){return "",errors.New("MATCH")};return filepath.Join(v.root,id),nil}
func versionName(seq int)string{return fmt.Sprintf("%016d.json",seq)}
func syncDir(path string)error{f,e:=os.Open(path);if e!=nil{return e};defer f.Close();return f.Sync()}
func(v *VersionStore)publish(dir string,record versionRecord)error{
 if e:=Validate(record.State);e!=nil{return e};raw,e:=json.Marshal(record);if e!=nil{return e}
 f,e:=os.CreateTemp(dir,".pending-");if e!=nil{return e};tmp:=f.Name();defer os.Remove(tmp)
 if _,e=f.Write(raw);e!=nil{f.Close();return e};if e=f.Sync();e!=nil{f.Close();return e};if e=f.Close();e!=nil{return e}
 if e=os.Link(tmp,filepath.Join(dir,versionName(record.State.Seq)));e!=nil{if errors.Is(e,os.ErrExist){if record.State.Seq==0{return errors.New("MATCH_EXISTS")};return errors.New("STALE")};return e}
 return syncDir(dir)
}
func(v *VersionStore)Create(id string,count int,seed uint32)(State,error){
 s,e:=NewMatch(count,seed,id);if e!=nil{return State{},e};dir,e:=v.dir(id);if e!=nil{return State{},e};if e=os.MkdirAll(dir,0700);e!=nil{return State{},e};if e=syncDir(v.root);e!=nil{return State{},e}
 if e=v.publish(dir,versionRecord{State:s,Seed:seed});e!=nil{return State{},e};return s,nil
}
func(v *VersionStore)versions(id string)(string,[]string,error){
 dir,e:=v.dir(id);if e!=nil{return "",nil,e};files,e:=os.ReadDir(dir);if e!=nil{return "",nil,e};names:=[]string{}
 for _,f:=range files{if strings.HasPrefix(f.Name(),".pending-"){continue};if f.IsDir()||f.Name()!=versionName(len(names)){return "",nil,errors.New("STORE_HISTORY")};names=append(names,f.Name())}
 if len(names)==0{return "",nil,errors.New("MATCH_NOT_FOUND")};return dir,names,nil
}
func readVersion(dir,name,id string,seq int)(versionRecord,error){
 var r versionRecord;raw,e:=os.ReadFile(filepath.Join(dir,name));if e!=nil{return r,e};if e=json.Unmarshal(raw,&r);e!=nil{return r,e}
 if r.State.MatchID!=id||r.State.Seq!=seq{return r,errors.New("STORE_HISTORY")};if e=Validate(r.State);e!=nil{return r,e}
 if seq==0{if r.Seed==0||r.Command!=nil{return r,errors.New("STORE_HISTORY")}}else if r.Seed!=0||r.Command==nil||r.Command.MatchID!=id||r.Command.Seq!=seq-1{return r,errors.New("STORE_HISTORY")};return r,nil
}
func(v *VersionStore)Load(id string)(State,error){dir,names,e:=v.versions(id);if e!=nil{return State{},e};r,e:=readVersion(dir,names[len(names)-1],id,len(names)-1);return r.State,e}
func(v *VersionStore)Apply(c Command)(State,error){
 old,e:=v.Load(c.MatchID);if e!=nil{return State{},e};next,e:=Apply(old,c);if e!=nil{return old,e};dir,e:=v.dir(c.MatchID);if e!=nil{return old,e}
 if e=v.publish(dir,versionRecord{State:next,Command:&c});e!=nil{return old,e};return next,nil
}
// Audit replays every durable command from the initial seed and verifies every
// state, including cash, obligations and exact physical jackpot denomination inventory.
func(v *VersionStore)Audit(id string)(State,error){
 dir,names,e:=v.versions(id);if e!=nil{return State{},e};var s State
 for i,name:=range names{record,e:=readVersion(dir,name,id,i);if e!=nil{return State{},e};if i==0{s,e=NewMatch(len(record.State.Players),record.Seed,id);if e==nil{legacy:=true;for _,p:=range record.State.Players{if p.Position!=rules.Chill{legacy=false;break}};if legacy{for j:=range s.Players{s.Players[j].Position=rules.Chill}}}}else{s,e=Apply(s,*record.Command)};if e!=nil||!reflect.DeepEqual(s,record.State){return State{},errors.New("STORE_HISTORY")}}
 return s,nil
}
