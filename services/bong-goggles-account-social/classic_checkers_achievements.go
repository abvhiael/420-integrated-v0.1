package social

import (
 "context"
 "encoding/json"
 "strings"
)

type ckAchievementProgress struct {
 earned map[string]bool
 captures int
 behind bool
}
func ckAchievementMaterial(board []string,c string)(int,int,int){
 count,kings,material:=0,0,0
 for _,p:=range board{if strings.ToLower(p)==c{count++;material++;if p==strings.ToUpper(c){kings++;material++}}}
 return count,kings,material
}
func (p *ckAchievementProgress) observe(before,after []string,seat,actor int,m checkersMove,continues bool){
 c,o:="b","r";if seat==1{c,o=o,c}
 _,_,a:=ckAchievementMaterial(before,c);n,_,b:=ckAchievementMaterial(before,o);_,k,a2:=ckAchievementMaterial(after,c);n2,_,b2:=ckAchievementMaterial(after,o)
 p.behind=p.behind||a<b||a2<b2
 if actor==seat&&m.From!=nil&&m.To!=nil{
  if before[*m.From]==c&&after[*m.To]==strings.ToUpper(c){p.earned["first-crown"]=true}
  if n2<n{p.captures+=n-n2;if p.captures>=2{p.earned["double-trouble"]=true};if p.captures>=3{p.earned["triple-threat"]=true}}
 }
 if k>=4{p.earned["royal-court"]=true}
 if !continues||actor!=seat{p.captures=0}
}
func(s *ClassicSessions) checkersMatchAchievements(ctx context.Context,viewer string,m CheckersRecordedMatch)([]string,error){
 p:=ckAchievementProgress{earned:map[string]bool{}}
 var previous []string
 var final struct{Board []string `json:"board"`;Continuation *int `json:"continuation"`}
 cursor:=int64(0)
 for cursor<m.Sequence{
  frames,seq,e:=s.CheckersReplay(ctx,viewer,m.ID,cursor);if e!=nil{return nil,e};if seq!=m.Sequence||len(frames)==0{return nil,ErrUnavailable}
  for _,f:=range frames{
   if f.Sequence!=cursor+1{return nil,ErrUnavailable}
   if e=json.Unmarshal(f.State,&final);e!=nil||len(final.Board)!=64{return nil,ErrUnavailable}
   if f.Move!=nil&&previous!=nil{p.observe(previous,final.Board,m.ViewerSeat,f.Move.Seat,checkersMove{From:f.Move.From,To:f.Move.To},final.Continuation!=nil)}
   previous=append([]string(nil),final.Board...);cursor=f.Sequence
  }
 }
 if m.Result=="win"{
  if p.behind{p.earned["against-odds"]=true}
  if m.FinishedReason=="no-legal-moves"{p.earned["wrong-game"]=true;opponent:="r";if m.ViewerSeat==1{opponent="b"};n,_,_:=ckAchievementMaterial(previous,opponent);if n==0{p.earned["clean-sweep"]=true}}
  if m.Opponent.Kind=="bot"&&m.Opponent.Difficulty=="hard"&&m.FinishedReason=="no-legal-moves"{p.earned["champion"]=true}
 }
 out:=[]string{};for _,id:=range []string{"first-crown","double-trouble","triple-threat","royal-court","clean-sweep","against-odds","wrong-game","champion"}{if p.earned[id]{out=append(out,id)}}
 return out,nil
}
