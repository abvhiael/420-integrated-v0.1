package main
import("os";"path/filepath";"strings";"testing")
func TestSS17PrivateConfiguration(t *testing.T){
 type config struct{Credential string;Nested struct{Key string}}
 dir:=t.TempDir();p:=filepath.Join(dir,"config.json")
 valid:=`{"Credential":"fixture-only","Nested":{"Key":"bound"}}`
 put:=func(raw string,mode os.FileMode){t.Helper();if e:=os.WriteFile(p,[]byte(raw),mode);e!=nil{t.Fatal(e)};if e:=os.Chmod(p,mode);e!=nil{t.Fatal(e)}}
 put(valid,0600);var v config;if !readPrivateConfig(p,&v)||v.Nested.Key!="bound"{t.Fatal("valid private config rejected")}
 put(valid,0644);if readPrivateConfig(p,&v){t.Fatal("public credential file accepted")}
 for _,raw:=range []string{`{"Credential":"a","credential":"b"}`,`{"Nested":{"Key":"a","key":"b"}}`,`{"Unexpected":true}`,`{}`+strings.Repeat(" ",65536)}{put(raw,0600);if readPrivateConfig(p,&v){t.Fatal("ambiguous or excessive private config accepted")}}
 put(valid,0600);link:=filepath.Join(dir,"link");if e:=os.Symlink(p,link);e!=nil{t.Fatal(e)};if readPrivateConfig(link,&v){t.Fatal("symlink config accepted")}
 if readPrivateConfig(dir,&v)||readPrivateConfig(filepath.Join(dir,"missing"),&v){t.Fatal("invalid file accepted")}
}
func TestSS17DatabaseBoundary(t *testing.T){
 good:="postgres://user:fixture@localhost/smoke?sslmode=verify-full&connect_timeout=5"
 if !validDatabaseDSN(good){t.Fatal("valid DSN rejected")}
 for _,raw:=range []string{"postgres://user@localhost/db?sslmode=disable","postgres://user@localhost/db?sslmode=verify-full&sslmode=disable","postgres://user@localhost/db?sslmode=verify-full&options=-csearch_path%3Dpublic","postgres://user@localhost/db?sslmode=verify-full&bad=%ZZ","postgres://user@localhost/db?sslmode=verify-full&application_name=x;y","postgres://localhost/db?sslmode=verify-full","postgres://user@localhost/db?sslmode=verify-full#x"}{if validDatabaseDSN(raw){t.Fatal("unsafe DSN accepted",raw)}}
}
