package main
import "testing"
func TestSS17SecurityToolchain(t *testing.T){
 for _,v:=range []string{"go1.23.12","go1.26.11","go1.26rc1","devel go1.27","go1.26","go1.26.12-custom",""}{if validSecurityToolchain(v){t.Fatal("unsafe toolchain accepted",v)}}
 for _,v:=range []string{"go1.26.12","go1.26.13","go1.27.1"}{if !validSecurityToolchain(v){t.Fatal("patched stable toolchain rejected",v)}}
}
