package rules

import (
 "encoding/json"
 "fmt"
 "io"
 "slices"
 "strings"
)

type Options struct {
 Scoring string `json:"scoring"`
 Finish string `json:"finish"`
 Robbing bool `json:"robbing"`
 Renege bool `json:"renege"`
 VoluntaryTrump bool `json:"voluntaryTrump"`
 AceHigh bool `json:"aceHigh"`
 DoubleSweep bool `json:"doubleSweep"`
 DealPackets []int `json:"dealPackets"`
}
type Config struct {
 Seed uint32 `json:"seed"`
 Seats int `json:"seats"`
 Preset string `json:"preset"`
 Options Options `json:"options"`
}
type Action struct {
 Type string `json:"type"`
 Seat int `json:"seat"`
 Revision int `json:"revision"`
 Card string `json:"card,omitempty"`
 Seed *uint32 `json:"seed,omitempty"`
}
type LedgerEntry struct {
 Key string `json:"key"`
 Hand int `json:"hand"`
 Award []int `json:"award"`
 Credited []int `json:"credited"`
}
type State struct {
 Version int `json:"version"`
 Profile string `json:"profile"`
 Config Config `json:"config"`
 Teams []int `json:"teams"`
 Scores []int `json:"scores"`
 Winners []int `json:"winners"`
 RNG uint32 `json:"rng"`
 Dealer int `json:"dealer"`
 HandNo int `json:"handNo"`
 Phase string `json:"phase"`
 Active *int `json:"active"`
 Trump *string `json:"trump"`
 Turned *string `json:"turned"`
 Hands [][]string `json:"hands"`
 Stock []string `json:"stock"`
 Dead []string `json:"dead"`
 Current []Play `json:"current"`
 Tricks []Trick `json:"tricks"`
 RobbingSeat *int `json:"robbingSeat"`
 RobResolved bool `json:"robResolved"`
 Ledger []LedgerEntry `json:"ledger"`
 Revision int `json:"revision"`
 History []Action `json:"history"`
 Events []map[string]any `json:"events"`
}
type ReplayRecord struct {
 Version int `json:"version"`
 Config Config `json:"config"`
 Actions []Action `json:"actions"`
}
func ptr[T any](v T)*T{return &v}
func emptyHands(n int)[][]string{a:=make([][]string,n);for i:=range a{a[i]=[]string{}};return a}
func Seating(n int)([]int,error){
 if !slices.Contains([]int{2,3,4,5,6,8,10},n){return nil,fmt.Errorf("unsupported seats")}
 teams:=make([]int,n);for i:=range teams{teams[i]=i;if n>=4&&n%2==0{teams[i]=i%2}}
 return teams,nil
}
func sideCount(t []int)int{return slices.Max(t)+1}
func ValidateConfig(c Config)error{
 teams,e:=Seating(c.Seats);if e!=nil{return e}
 o:=c.Options
 if !slices.Contains([]string{"atlantic","plain-tricks","historic-majority","net-difference"},c.Preset)||!slices.Contains([]string{"trick-bonus","tricks","majority","difference"},o.Scoring)||!slices.Contains([]string{"hand-threshold","immediate","exact"},o.Finish){return fmt.Errorf("invalid rules")}
 if !slices.Equal(o.DealPackets,[]int{3,2})&&!slices.Equal(o.DealPackets,[]int{2,3}){return fmt.Errorf("invalid packets")}
 if (o.Scoring=="majority"||o.Scoring=="difference")&&sideCount(teams)!=2{return fmt.Errorf("scoring requires two sides")}
 if o.Finish=="immediate"&&(o.Scoring!="tricks"||o.DoubleSweep){return fmt.Errorf("invalid immediate options")};return nil
}
func RandomBelow(seed uint32,n int)(uint32,int){
 bound:=(uint64(1)<<32)/uint64(n)*uint64(n)
 for{seed=seed*1664525+1013904223;if uint64(seed)<bound{return seed,int(seed%uint32(n))}}
}
func Shuffle(seed uint32)([]string,uint32){
 cards:=Deck();for i:=len(cards)-1;i>0;i--{var j int;seed,j=RandomBelow(seed,i+1);cards[i],cards[j]=cards[j],cards[i]};return cards,seed
}
func CreateGame(c Config)(*State,error){
 if e:=ValidateConfig(c);e!=nil{return nil,e};teams,_:=Seating(c.Seats);rng,d:=RandomBelow(c.Seed,c.Seats)
 c.Options.DealPackets=slices.Clone(c.Options.DealPackets)
 return &State{Version:1,Profile:"45s-atlantic-v1",Config:c,Teams:teams,Scores:make([]int,sideCount(teams)),Winners:[]int{},RNG:rng,Dealer:d,Phase:"setup",Active:ptr(d),Hands:emptyHands(c.Seats),Stock:Deck(),Dead:[]string{},Current:[]Play{},Tricks:[]Trick{},Ledger:[]LedgerEntry{},History:[]Action{},Events:[]map[string]any{}},nil
}
func legal(s *State)[]Action{
 a:=[]Action{};if s.Active==nil{return a}
 seat:=*s.Active;add:=func(t,c string){a=append(a,Action{Type:t,Seat:seat,Revision:s.Revision,Card:c})}
 switch s.Phase{
 case "setup","deal":add("deal","")
 case "hand-settlement":add("next-hand","")
 case "rob":add("decline","");for _,c:=range s.Hands[seat]{add("rob",c)}
 case "trick":lead:="";if len(s.Current)>0{lead=s.Current[0].Card};for _,c:=range LegalCards(s.Hands[seat],lead,*s.Trump,s.Config.Options.Renege,s.Config.Options.VoluntaryTrump){add("play",c)}
 };return a
}
func LegalActions(s *State)[]Action{return legal(s)}
func cloneState(s *State)*State{
 // The state is cloned through its JSON representation to preserve array/object semantics.
 b,_:=json.Marshal(s);var out State;_ = json.Unmarshal(b,&out);return &out
}
func event(s *State,t string,fields map[string]any){fields["type"]=t;s.Events=append(s.Events,fields)}
func clearHand(s *State){s.Hands=emptyHands(s.Config.Seats);s.Stock=Deck();s.Dead=[]string{};s.Current=[]Play{};s.Tricks=[]Trick{};s.Trump=nil;s.Turned=nil;s.RobbingSeat=nil;s.RobResolved=false}
func deal(s *State){
 cards,rng:=Shuffle(s.RNG);s.RNG=rng;dealFromDeck(s,cards)
}
func dealFromDeck(s *State,cards []string){
 s.HandNo++;s.Hands=emptyHands(s.Config.Seats);k:=0;n:=s.Config.Seats
 for _,count:=range s.Config.Options.DealPackets{for off:=1;off<=n;off++{i:=(s.Dealer+off)%n;s.Hands[i]=append(s.Hands[i],cards[k:k+count]...);k+=count}}
 s.Stock=slices.Clone(cards[k:]);s.Turned=ptr(cards[k]);s.Trump=ptr(PhysicalSuit(cards[k]));s.Dead=[]string{};s.Current=[]Play{};s.Tricks=[]Trick{}
 r:=Robber(s.Hands,*s.Turned,s.Dealer,s.Config.Options.Robbing);s.RobbingSeat=nil;s.RobResolved=r<0
 if r<0{s.Phase="trick";s.Active=ptr((s.Dealer+1)%n)}else{s.Phase="rob";s.Active=ptr(r);s.RobbingSeat=ptr(r)}
 event(s,"dealt",map[string]any{"hand":s.HandNo,"dealer":s.Dealer,"turned":*s.Turned,"trump":*s.Trump,"robbingSeat":s.RobbingSeat})
}
func award(s *State,key string,a []int){
 before:=s.Scores;score,winners:=SettleScores(s.Config.Options.Finish,before,a);credit:=make([]int,len(a));for i:=range a{credit[i]=score[i]-before[i]}
 s.Ledger=append(s.Ledger,LedgerEntry{key,s.HandNo,slices.Clone(a),credit});s.Scores=score;s.Winners=winners
 event(s,"score",map[string]any{"key":key,"hand":s.HandNo,"award":slices.Clone(a),"credited":credit,"scores":slices.Clone(score)})
}
func finish(s *State){for _,h:=range s.Hands{s.Dead=append(s.Dead,h...)};s.Hands=emptyHands(s.Config.Seats);s.Phase="complete";s.Active=nil;event(s,"complete",map[string]any{"winners":slices.Clone(s.Winners),"scores":slices.Clone(s.Scores)})}
func Apply(state *State,a Action)(*State,error){return apply(state,a,nil)}
func apply(state *State,a Action,privateDeck []string)(*State,error){
 if state==nil{return nil,fmt.Errorf("nil state")}
 if a.Type=="rematch"{
  if state.Phase!="complete"||a.Revision!=state.Revision||a.Seat<0||a.Seat>=state.Config.Seats||a.Card!=""||a.Seed==nil||*a.Seed==state.Config.Seed{return nil,fmt.Errorf("invalid rematch")}
  c:=state.Config;c.Seed=*a.Seed;return CreateGame(c)
 }
 if a.Seed!=nil||!slices.Contains(legal(state),a){return nil,fmt.Errorf("illegal command")}
 s:=cloneState(state);s.Events=[]map[string]any{};n:=s.Config.Seats;o:=s.Config.Options
 switch a.Type{
 case "deal":if privateDeck==nil{deal(s)}else{dealFromDeck(s,privateDeck)}
 case "next-hand":s.Dealer=(s.Dealer+1)%n;clearHand(s);s.Phase="deal";s.Active=ptr(s.Dealer);event(s,"next-hand",map[string]any{"dealer":s.Dealer})
 case "rob","decline":
  if a.Type=="rob"{h,stock,dead,e:=Exchange(s.Hands[a.Seat],s.Stock,*s.Turned,a.Card);if e!=nil{return nil,e};s.Hands[a.Seat]=h;s.Stock=stock;s.Dead=append(s.Dead,dead...)}
  s.RobResolved=true;s.Phase="trick";s.Active=ptr((s.Dealer+1)%n);event(s,a.Type,map[string]any{"seat":a.Seat})
 case "play":
  h:=s.Hands[a.Seat];i:=slices.Index(h,a.Card);s.Hands[a.Seat]=append(h[:i:i],h[i+1:]...);s.Current=append(s.Current,Play{Seat:a.Seat,Card:a.Card});event(s,"played",map[string]any{"seat":a.Seat,"card":a.Card})
  if len(s.Current)<n{s.Active=ptr((a.Seat+1)%n)}else{
   cards:=[]string{};for _,p:=range s.Current{cards=append(cards,p.Card)}
   winner:=s.Current[TrickWinner(cards,*s.Trump,o.AceHigh)].Seat;s.Tricks=append(s.Tricks,Trick{Plays:s.Current,Winner:winner});s.Current=[]Play{};s.Active=ptr(winner)
   event(s,"trick",map[string]any{"number":len(s.Tricks),"winner":winner,"side":s.Teams[winner]})
   if o.Finish=="immediate"{a:=make([]int,len(s.Scores));a[s.Teams[winner]]=5;award(s,fmt.Sprintf("%d:trick:%d",s.HandNo,len(s.Tricks)),a)}
   if len(s.Tricks)==5&&o.Finish!="immediate"{
    counts:=make([]int,len(s.Scores));for _,t:=range s.Tricks{counts[s.Teams[t.Winner]]++}
    bonus:=-1;if o.Scoring=="trick-bonus"{b:=HighestTrump(s.Tricks,*s.Trump,s.Teams);if b!=nil{bonus=b.Side;event(s,"highest-trump",map[string]any{"card":b.Card,"side":b.Side})}}
    award(s,fmt.Sprintf("%d:hand",s.HandNo),HandAwards(o.Scoring,counts,bonus,o.DoubleSweep))
   }
   if len(s.Winners)>0{finish(s)}else if len(s.Tricks)==5{s.Phase="hand-settlement";s.Active=ptr(s.Dealer);event(s,"hand-settlement",map[string]any{"hand":s.HandNo})}
  }
 }
 s.Revision++;s.History=append(s.History,a)
 if e:=validateConservation(s);e!=nil{return nil,e};return s,nil
}
func validateConservation(s *State)error{
 cards:=append(slices.Clone(s.Stock),s.Dead...);for _,h:=range s.Hands{cards=append(cards,h...)};for _,p:=range s.Current{cards=append(cards,p.Card)};for _,t:=range s.Tricks{for _,p:=range t.Plays{cards=append(cards,p.Card)}}
 expected:=Deck();slices.Sort(cards);slices.Sort(expected)
 if !slices.Equal(cards,expected){return fmt.Errorf("card conservation")};if s.Revision!=len(s.History){return fmt.Errorf("revision mismatch")};return nil
}
func ExportReplay(s *State)ReplayRecord{return ReplayRecord{1,s.Config,slices.Clone(s.History)}}
func Replay(r ReplayRecord)(*State,error){
 if r.Version!=1||r.Actions==nil{return nil,fmt.Errorf("invalid replay envelope")};s,e:=CreateGame(r.Config);if e!=nil{return nil,e}
 for _,a:=range r.Actions{if a.Type=="rematch"{return nil,fmt.Errorf("rematch uses separate replay")};s,e=Apply(s,a);if e!=nil{return nil,e}};return s,nil
}
// Decode strict canonical JSON. Imported state is always reconstructed by replay.
func DecodeReplay(data []byte)(*State,error){
 var raw map[string]json.RawMessage;if e:=json.Unmarshal(data,&raw);e!=nil{return nil,e};if !exactFields(raw,[]string{"version","config","actions"}){return nil,fmt.Errorf("invalid replay fields")};var cfg map[string]json.RawMessage;if e:=json.Unmarshal(raw["config"],&cfg);e!=nil||!exactFields(cfg,[]string{"seed","seats","preset","options"}){return nil,fmt.Errorf("invalid config fields")};var opts map[string]json.RawMessage;if e:=json.Unmarshal(cfg["options"],&opts);e!=nil||!exactFields(opts,[]string{"scoring","finish","robbing","renege","voluntaryTrump","aceHigh","doubleSweep","dealPackets"}){return nil,fmt.Errorf("invalid option fields")};var actions []map[string]json.RawMessage;if e:=json.Unmarshal(raw["actions"],&actions);e!=nil||actions==nil{return nil,fmt.Errorf("invalid actions")};for _,a:=range actions{var kind string;if e:=json.Unmarshal(a["type"],&kind);e!=nil{return nil,e};keys:=[]string{"type","seat","revision"};if kind=="play"||kind=="rob"{keys=append(keys,"card")};if !exactFields(a,keys){return nil,fmt.Errorf("invalid action fields")}};var r ReplayRecord;d:=json.NewDecoder(strings.NewReader(string(data)));d.DisallowUnknownFields();if e:=d.Decode(&r);e!=nil{return nil,e}
 var extra any;if e:=d.Decode(&extra);e!=io.EOF{return nil,fmt.Errorf("trailing JSON")}
 return Replay(r)
}

func exactFields(record map[string]json.RawMessage,keys []string)bool{if len(record)!=len(keys){return false};for _,k:=range keys{v,ok:=record[k];if !ok||string(v)=="null"{return false}};return true}
