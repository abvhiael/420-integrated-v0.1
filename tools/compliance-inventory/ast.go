// Read-only syntax inventory. Never execute the inspected source.
package main

import (
 "bufio"
 "bytes"
 "encoding/json"
 "fmt"
 "go/ast"
 "go/format"
 "go/parser"
 "go/token"
 "os"
 "regexp"
 "strconv"
 "strings"
)
type obj = map[string]any
var ddl = regexp.MustCompile("(?i)\\b(create|alter|drop|grant|revoke|comment on)\\s+(?:(?:or replace|unique|temporary|temp|unlogged)\\s+)?(?:table|index|schema|role|policy|trigger|function|view|type|sequence|extension|materialized|domain|[a-z_]+\\s+on)\\b")
func render(fs *token.FileSet,n ast.Node) string {
 if n==nil{return ""}
 var b bytes.Buffer
 if err:=format.Node(&b,fs,n);err!=nil{panic(err)}
 return b.String()
}
func fields(fs *token.FileSet, fl *ast.FieldList) []obj {
 out:=[]obj{}
 if fl==nil{return out}
 for _,f:=range fl.List{
  names:=[]string{}
  for _,n:=range f.Names{names=append(names,n.Name)}
  tag:=""
  if f.Tag!=nil{tag,_=strconv.Unquote(f.Tag.Value)}
  out=append(out,obj{"names":names,"type":render(fs,f.Type),"tag":tag,"line":fs.Position(f.Pos()).Line})
 }
 return out
}
func stringExpr(n ast.Expr) (string,bool) {
 switch x:=n.(type){
 case *ast.BasicLit:
  if x.Kind==token.STRING{s,e:=strconv.Unquote(x.Value);return s,e==nil}
 case *ast.BinaryExpr:
  if x.Op==token.ADD{a,ok:=stringExpr(x.X);b,ok2:=stringExpr(x.Y);return a+b,ok&&ok2}
 case *ast.ParenExpr:return stringExpr(x.X)
 }
 return "",false
}
func scan(path,source string,owned bool) obj {
 fs:=token.NewFileSet()
 mode:=parser.AllErrors|parser.ParseComments
 if !owned{mode=parser.ImportsOnly}
 f,e:=parser.ParseFile(fs,path,source,mode)
 r:=obj{"path":path,"owned":owned,"imports":[]obj{}}
 if e!=nil{r["parse_error"]=e.Error();return r}
 imports:=[]obj{}
 for _,i:=range f.Imports{
  p,err:=strconv.Unquote(i.Path.Value);if err!=nil{panic(err)}
  name:="";if i.Name!=nil{name=i.Name.Name}
  imports=append(imports,obj{"path":p,"alias":name,"line":fs.Position(i.Pos()).Line})
 }
 r["package"]=f.Name.Name;r["imports"]=imports
 if !owned{return r}
 funcs,types,values,routes,sql,embeds:=[]obj{},[]obj{},[]obj{},[]obj{},[]obj{},[]obj{}
 for _,d:=range f.Decls{
  switch x:=d.(type){
  case *ast.FuncDecl:
   funcs=append(funcs,obj{"name":x.Name.Name,"line":fs.Position(x.Pos()).Line,"receiver":fields(fs,x.Recv),"parameters":fields(fs,x.Type.Params),"results":fields(fs,x.Type.Results),"type_parameters":fields(fs,x.Type.TypeParams),"signature":render(fs,x.Type),"test":strings.HasSuffix(path,"_test.go")})
  case *ast.GenDecl:
   for _,spec:=range x.Specs{
    switch y:=spec.(type){
    case *ast.TypeSpec:
     t:=obj{"name":y.Name.Name,"line":fs.Position(y.Pos()).Line,"expression":render(fs,y.Type),"type_parameters":fields(fs,y.TypeParams),"alias":y.Assign.IsValid()}
     switch z:=y.Type.(type){
     case *ast.StructType:t["kind"]="struct";t["fields"]=fields(fs,z.Fields)
     case *ast.InterfaceType:t["kind"]="interface";t["members"]=fields(fs,z.Methods)
     default:t["kind"]="other"
     }
     types=append(types,t)
    case *ast.ValueSpec:
     ns:=[]string{};for _,n:=range y.Names{ns=append(ns,n.Name)}
     typ:="";if y.Type!=nil{typ=render(fs,y.Type)}
     values=append(values,obj{"names":ns,"kind":x.Tok.String(),"line":fs.Position(y.Pos()).Line,"type":typ})
    }
   }
  }
 }
 seen:=map[string]bool{}
 ast.Inspect(f,func(n ast.Node)bool{
  expr,ok:=n.(ast.Expr);if !ok{return true}
  s,ok:=stringExpr(expr);if !ok{return true}
  line:=fs.Position(expr.Pos()).Line
  if strings.HasPrefix(s,"/api/")||strings.HasPrefix(s,"/private/")||strings.HasPrefix(s,"/v1/")||s=="/health"||s=="/ready"||s=="/healthz"||s=="/readyz"{
   if !strings.ContainsAny(s,"\n\r"){routes=append(routes,obj{"value":s,"line":line})}
  }
  if ddl.MatchString(s){
   key:=fmt.Sprintf("%d:%s",line,s)
   if !seen[key]{sql=append(sql,obj{"line":line,"sql":s});seen[key]=true}
  }
  if _,ok:=expr.(*ast.BinaryExpr);ok{return false}
  return true
 })
 for _,g:=range f.Comments{for _,c:=range g.List{if strings.HasPrefix(c.Text,"//go:embed "){embeds=append(embeds,obj{"pattern":strings.TrimPrefix(c.Text,"//go:embed "),"line":fs.Position(c.Pos()).Line})}}}
 r["functions"]=funcs;r["types"]=types;r["values"]=values;r["route_literals"]=routes;r["sql_literals"]=sql;r["embeds"]=embeds
 return r
}
func main(){
 in:=bufio.NewScanner(os.Stdin);in.Buffer(make([]byte,64*1024),128*1024*1024)
 out:=json.NewEncoder(os.Stdout);out.SetEscapeHTML(false)
 for in.Scan(){
  var v struct{Path string;Source string;Owned bool}
  if e:=json.Unmarshal(in.Bytes(),&v);e!=nil{panic(e)}
  if e:=out.Encode(scan(v.Path,v.Source,v.Owned));e!=nil{panic(e)}
 }
 if e:=in.Err();e!=nil{panic(e)}
}
