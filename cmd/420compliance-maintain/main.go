package main

import (
 "context"
 "fmt"
 "encoding/json"
 "os"
 "time"
 c "github.com/420integrated/420-integrated/services/complianceauth"
)
func run()int{
 if len(os.Args)==2&&os.Args[1]=="migration-inventory"{b,e:=c.R14MigrationInventory();if e!=nil{return 1};fmt.Print(string(b));return 0}
 if len(os.Args)!=3{return 2}
 ctx,cancel:=context.WithTimeout(context.Background(),10*time.Minute);defer cancel()
 switch os.Args[1]{
 case "migrate":if c.R14Migrate(ctx,os.Args[2])!=nil{return 1};fmt.Println("MIGRATIONS_VERIFIED; release permission not inferred");return 0
 case "monitor":b,e:=c.R14Monitor(ctx,os.Args[2]);if e!=nil{return 1};fmt.Println(string(b));var status struct{Overall string};if json.Unmarshal(b,&status)!=nil||status.Overall!="OK"{return 1};return 0
 };return 2
}
func main(){code:=run();if code!=0{fmt.Fprintln(os.Stderr,"maintenance refused or unavailable")};os.Exit(code)}
