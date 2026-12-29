package social
import("reflect";"testing";ru "github.com/420integrated/420-integrated/packages/rummy")
func TestRUM07BotProjection(t *testing.T){
 a,e:=ru.New(ru.Settings{MatchID:"bot-test",Variant:"joker",Mode:"local",PlayerCount:2,Config:ru.Config{Kind:"hands",Limit:1},Avatars:[]string{"avatar-01","avatar-02"}});if e!=nil{t.Fatal(e)};if _,e=a.Start("start",0);e!=nil{t.Fatal(e)};s:=a.PrivateState();v,e:=a.SeatState(*s.Turn);if e!=nil{t.Fatal(e)}
 for _,level:=range []string{"easy","medium","hard"}{x,e:=rummyComputer(v,level);if e!=nil{t.Fatal(e)};v["stock"]=[]string{"joker-red","joker-black"};v["hands"]=[][]string{{"clubs-a"},{"hearts-k"}};y,e:=rummyComputer(v,level);if e!=nil||!reflect.DeepEqual(x,y){t.Fatal("hidden information changed policy",level,e)}}
}
