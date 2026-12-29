// Inventory-only parser: no application code is built or executed.
package main
import (
 "encoding/json"
 "go/ast"
 "go/parser"
 "go/token"
 "os"
 "sort"
 "strconv"
 "strings"
)
type Ref struct { Line int `json:"line"`; Kind string `json:"kind"`; Value string `json:"value"` }
type File struct { Path string `json:"path"`; Package string `json:"package"`; Imports []string `json:"imports"`; References []Ref `json:"references"`; Routes []Ref `json:"routes"`; Class string `json:"class"` }
func main() {
 var paths []string
 if err:=json.NewDecoder(os.Stdin).Decode(&paths);err!=nil{panic(err)}
 sort.Strings(paths)
 out:=[]File{}
 for _,p:=range paths {
  fs:=token.NewFileSet()
  f,err:=parser.ParseFile(fs,p,nil,parser.AllErrors);if err!=nil{panic(err)}
  row:=File{Path:p,Package:f.Name.Name,Imports:[]string{},References:[]Ref{},Routes:[]Ref{},Class:"reference_candidate"}
  if strings.HasSuffix(p,"_test.go"){row.Class="test_fixture"}else if p=="media/api/ecosystem_share.go"{row.Class="media_share_provider"}else if p=="services/smoke-signals/communities.go"{row.Class="community_share_consumer"}else if p=="media/api/server.go"{row.Class="upstream_api"}
  for _,i:=range f.Imports {v,e:=strconv.Unquote(i.Path.Value);if e!=nil{panic(e)};row.Imports=append(row.Imports,v)}
  ast.Inspect(f,func(n ast.Node)bool{
   switch x:=n.(type){
   case *ast.Ident:
    if strings.Contains(strings.ToLower(x.Name),"doobtube"){row.References=append(row.References,Ref{fs.Position(x.Pos()).Line,"identifier",x.Name})}
   case *ast.BasicLit:
    if x.Kind==token.STRING {v,e:=strconv.Unquote(x.Value);if e==nil&&strings.Contains(strings.ToLower(v),"doobtube"){row.References=append(row.References,Ref{fs.Position(x.Pos()).Line,"string","DoobTube reference"})}}
   case *ast.CallExpr:
    if s,ok:=x.Fun.(*ast.SelectorExpr);ok&&s.Sel.Name=="HandleFunc"&&len(x.Args)>0 {if a,ok:=x.Args[0].(*ast.BasicLit);ok&&a.Kind==token.STRING{v,e:=strconv.Unquote(a.Value);if e==nil{row.Routes=append(row.Routes,Ref{fs.Position(a.Pos()).Line,"HandleFunc",v})}}}
   };return true
  });out=append(out,row)
 }
 if err:=json.NewEncoder(os.Stdout).Encode(out);err!=nil{panic(err)}
}
