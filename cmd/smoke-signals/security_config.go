package main

import(
 "io"
 "net/url"
 "os"
 "github.com/420integrated/420-integrated/services/smoke-signals"
)

const maxPrivateConfig=65536

// Check the opened descriptor, not just the path, and bound the actual read.
// Never print file contents, DSNs, credentials, or decoder diagnostics.
func readPrivateConfig(path string,out any)bool{
 before,e:=os.Lstat(path)
 if e!=nil||!before.Mode().IsRegular()||before.Mode().Perm()&0077!=0||before.Size()>maxPrivateConfig{return false}
 f,e:=os.Open(path);if e!=nil{return false};defer f.Close()
 opened,e:=f.Stat();if e!=nil||!os.SameFile(before,opened)||!opened.Mode().IsRegular()||opened.Mode().Perm()&0077!=0||opened.Size()>maxPrivateConfig{return false}
 raw,e:=io.ReadAll(io.LimitReader(f,maxPrivateConfig+1));if e!=nil||len(raw)>maxPrivateConfig{return false}
 after,e:=f.Stat();if e!=nil||!after.Mode().IsRegular()||after.Mode().Perm()&0077!=0||after.Size()!=opened.Size()||!after.ModTime().Equal(opened.ModTime()){return false}
 return smokesignals.DecodeSecurityJSON(raw,out)
}

// url.URL.Query silently drops malformed query components. Reject the
// complete malformed DSN before lib/pq can interpret it differently.
func validDatabaseDSN(raw string)bool{
 u,e:=url.Parse(raw)
 if e!=nil||u.User==nil||u.User.Username()==""||u.Hostname()==""||u.Fragment!=""||u.Opaque!=""||(u.Scheme!="postgres"&&u.Scheme!="postgresql"){return false}
 q,e:=url.ParseQuery(u.RawQuery);if e!=nil||q.Get("sslmode")!="verify-full"||len(q["sslmode"])!=1{return false}
 for k,v:=range q{if len(v)!=1||(k!="sslmode"&&k!="sslrootcert"&&k!="connect_timeout"&&k!="application_name"){return false}}
 return true
}
