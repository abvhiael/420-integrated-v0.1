package canasta

import "sort"

// LegalMoves returns a validated witness for each currently actionable command category.
// Actual commands still undergo the full atomic validation path.
func exitWitness(s *State,i int)(Command,bool){if s.Permission=="no"{return Command{},false};h:=s.Hands[i];discards:=[]string{""};seen:=map[string]bool{};for _,c:=range h{r:=rank(c);if !seen[r]{seen[r]=true;discards=append(discards,c)}};g:=melds(s,i)
 for _,discard:=range discards{keep:=filter(h,func(c string)bool{return c!=discard});w:=filter(keep,wild);b:=filter(keep,black);if len(b)>0&&len(b)<3{continue};initial:=[]Meld{};if len(b)>0{initial=append(initial,Meld{"3",b})};type key struct{k,u,completed int;own,existing bool};memo:=map[key]bool{}
  var search func(k,u int,plan []Meld,completed int,own,existing bool)(Command,bool)
  search=func(k,u int,plan []Meld,completed int,own,existing bool)(Command,bool){id:=key{k,u,completed,own,existing};if memo[id]{return Command{},false};memo[id]=true;if k==len(ranks){if u!=len(w)||completed<profiles[s.Players].Canastas{return Command{},false};for _,concealed:=range []bool{false,true}{cmd:=Command{Type:"out",Seat:i,Version:s.Version,Melds:plan,Discard:discard,Concealed:concealed};if safe(func(){goOut(clone(s),i,cmd)})==nil{return cmd,true}};return Command{},false}
   r:=ranks[k];n:=filter(keep,func(c string)bool{return rank(c)==r});idx:=meldIndex(g,r);cap,old:=3,0;if idx>=0{cap-=count(g[idx].Cards,wild);old=len(g[idx].Cards)};for z:=0;z<=cap&&u+z<=len(w);z++{ids:=concat(n,w[u:u+z]);if len(ids)>0&&idx<0&&(len(n)<2||len(ids)<3){continue};done:=old+len(ids)>=7;created:=idx<0||has(s.Created,r);next:=append([]Meld{},plan...);if len(ids)>0{next=append(next,Meld{r,ids})};cc:=completed;if done{cc++};if hit,ok:=search(k+1,u+z,next,cc,own||(done&&created),existing||(len(ids)>0&&idx>=0&&!has(s.Created,r)));ok{return hit,true}};return Command{},false}
  if hit,ok:=search(0,0,initial,0,false,s.UsedExisting);ok{return hit,true}
 };return Command{},false}
func meldWitness(s *State,i int)([]Meld,bool){h:=s.Hands[i];w:=filter(h,wild);sort.SliceStable(w,func(i,j int)bool{if value(w[i])!=value(w[j]){return value(w[i])>value(w[j])};return less(w[i],w[j])});g:=melds(s,i);need:=0;if !opened(s,i){need=OpeningMinimum(s.Scores[i])};states:=map[planKey]planEntry{{0,0,0}:{0,[]Meld{}}}
 for _,r:=range ranks{n:=filter(h,func(c string)bool{return rank(c)==r});idx:=meldIndex(g,r);cap,old:=3,0;if idx>=0{cap-=count(g[idx].Cards,wild);old=len(g[idx].Cards)};next:=map[planKey]planEntry{};for _,key:=range orderedPlanKeys(states){entry:=states[key];for a:=0;a<=len(n);a++{for z:=0;z<=cap&&key.used+z<=len(w);z++{size:=a+z;if size>0&&idx<0&&(a<2||size<3){continue};used,consumed:=key.used+z,key.consumed+size;if consumed>=len(h){continue};completed:=key.completed;if old+size>=7{completed++};ids:=concat(n[:a],w[key.used:used]);points:=entry.points+sum(ids);p:=append([]Meld{},entry.plan...);if size>0{p=append(p,Meld{r,ids})};nk:=planKey{used,consumed,completed};prev,ok:=next[nk];if !ok||points>prev.points{next[nk]=planEntry{points,p}}}}};states=next}
 for _,key:=range orderedPlanKeys(states){e:=states[key];if key.consumed==0||e.points<need{continue};if safe(func(){n:=clone(s);batches(n,i,e.plan,false,false,"");require(len(n.Hands[i])>=2||len(n.Hands[i])==1&&eligible(n,i),"no-legal-discard")})==nil{return e.plan,true}};return nil,false}
func LegalMoves(s *State,i int)[]Command{out:=[]Command{};for _,kind:=range phaseActions(s,i){c:=Command{Type:kind,Seat:i,Version:s.Version};switch kind{case "capture":p,ok:=capturePlan(s,i);if !ok{continue};c.Melds=p
 case "meld":p,ok:=meldWitness(s,i);if !ok{continue};c.Melds=p
 case "out","ask":p,ok:=exitWitness(s,i);if !ok{continue};c=p;c.Type=kind
 case "discard":if len(s.Hands[i])<2&&!(len(s.Hands[i])==1&&eligible(s,i)){continue};c.Card=s.Hands[i][0]
 case "respond":no:=false;c.Accept=&no
 };out=append(out,c)};return out}
func Actions(s *State,i int)[]string{a:=[]string{};for _,c:=range LegalMoves(s,i){a=append(a,c.Type)};return a}
