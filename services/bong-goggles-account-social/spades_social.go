package social

import(
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "fmt"
 "reflect"
 "sort"
 "time"
 sp "github.com/420integrated/420-integrated/packages/spadesdeck"
)
type SpadesHistory struct {
 ID string `json:"id"`; RoomID string `json:"roomId"`; Phase string `json:"phase"`; Seat int `json:"seat"`
 Seats []SpadesSeat `json:"seats"`; Hands []sp.HandReview `json:"hands"`; Summary *sp.MatchSummary `json:"summary"`
 RematchRoom string `json:"rematchRoom,omitempty"`; RematchVotes int `json:"rematchVotes"`; Voted bool `json:"voted"`
}
type SpadesStats struct {
 GamesPlayed int `json:"gamesPlayed"`; Wins int `json:"wins"`; Losses int `json:"losses"`; WinPercentage float64 `json:"winPercentage"`
 HandsPlayed int `json:"handsPlayed"`; ContractsFulfilled int `json:"contractsFulfilled"`
 AverageBid float64 `json:"averageBid"`; AverageTricks float64 `json:"averageTricks"`; BiddingAccuracy float64 `json:"biddingAccuracy"`
 SuccessfulNil int `json:"successfulNil"`; FailedNil int `json:"failedNil"`; BagsAccumulated int `json:"bagsAccumulated"`; BagPenalties int `json:"bagPenalties"`
 WinningStreak int `json:"winningStreak"`; BestStreak int `json:"bestStreak"`; BestPartnership *SpadesPair `json:"bestPartnership"`
 LeaderboardOptIn bool `json:"leaderboardOptIn"`
}
type SpadesPair struct{Subject string `json:"subject"`; Name string `json:"name"`; Games int `json:"games"`; Wins int `json:"wins"`}
type SpadesRank struct{Subject string `json:"subject"`; Name string `json:"name"`; Games int `json:"games"`; Wins int `json:"wins"`; WinPercentage float64 `json:"winPercentage"`}
func(s *Store)ReadySpadesSocial(ctx context.Context)error{
 var ok bool
 e:=s.DB.QueryRowContext(ctx,`SELECT
 (SELECT bool_and(has_table_privilege(current_user,t,'SELECT') AND has_table_privilege(current_user,t,'INSERT') AND NOT has_any_column_privilege(current_user,t,'UPDATE') AND NOT has_table_privilege(current_user,t,'DELETE,TRUNCATE')) FROM unnest(ARRAY['bg_account_social.spades_chat','bg_account_social.spades_reactions','bg_account_social.spades_chat_reports','bg_account_social.spades_chat_hidden','bg_account_social.spades_rematch_votes','bg_account_social.spades_rematches','bg_account_social.spades_shares']) t)
 AND has_table_privilege(current_user,'bg_account_social.spades_rank_consent','SELECT') AND has_table_privilege(current_user,'bg_account_social.spades_rank_consent','INSERT') AND has_column_privilege(current_user,'bg_account_social.spades_rank_consent','enabled','UPDATE') AND NOT has_column_privilege(current_user,'bg_account_social.spades_rank_consent','subject','UPDATE') AND NOT has_table_privilege(current_user,'bg_account_social.spades_rank_consent','UPDATE,DELETE,TRUNCATE')`).Scan(&ok)
 if e!=nil{return e};if !ok{return ErrUnavailable};return nil
}
func spadesSocialHistory(ctx context.Context,tx *sql.Tx,viewer,id string)(SpadesHistory,error){
 var out SpadesHistory
 if !uuid.MatchString(viewer)||!uuid.MatchString(id){return out,ErrInvalid}
 if e:=spadesMember(ctx,tx,id,viewer);e!=nil{return out,e};r,e:=spadesRead(ctx,tx,id);if e!=nil{return out,e}
 v,e:=r.engine.Project(spadesSeat(r,viewer));if e!=nil{return out,e}
 out=SpadesHistory{ID:id,RoomID:r.room,Phase:r.phase,Seat:spadesSeat(r,viewer),Seats:r.seats,Hands:[]sp.HandReview{},Summary:v.Summary}
 rows,e:=tx.QueryContext(ctx,"SELECT hand_number,result FROM bg_account_social.spades_hands WHERE match_id=$1 ORDER BY hand_number LIMIT 201",id);if e!=nil{return out,e}
 ledger:=sp.NewScoreLedger()
 for rows.Next(){var n int;var raw []byte;var h sp.HandReview;if e=rows.Scan(&n,&raw);e!=nil{rows.Close();return out,e};if ctx.Err()!=nil||len(raw)>2<<20||n!=len(out.Hands)+1||n>len(r.state.Ledger.Entries)||json.Unmarshal(raw,&h)!=nil||h.HandNumber!=n||len(h.Tricks)!=13{rows.Close();return out,ErrUnavailable};entry:=r.state.Ledger.Entries[n-1];if !reflect.DeepEqual(h.Bids,entry.Bids)||!reflect.DeepEqual(h.Taken,entry.Taken)||!reflect.DeepEqual(h.Breakdown,entry.Breakdown)||!reflect.DeepEqual(h.Scores,entry.Scores){rows.Close();return out,ErrUnavailable};next,e:=spadesVerifyReview(ledger,h);if e!=nil{rows.Close();return out,e};ledger=next;out.Hands=append(out.Hands,h)}
 e=rows.Err();rows.Close();if e!=nil{return out,e};if len(out.Hands)!=v.CompletedHands{return out,ErrUnavailable}
 if e=tx.QueryRowContext(ctx,"SELECT count(*),COALESCE(bool_or(subject=$2),false) FROM bg_account_social.spades_rematch_votes WHERE match_id=$1",id,viewer).Scan(&out.RematchVotes,&out.Voted);e!=nil{return out,e}
 e=tx.QueryRowContext(ctx,"SELECT room_id FROM bg_account_social.spades_rematches WHERE match_id=$1",id).Scan(&out.RematchRoom);if e!=nil&&!errors.Is(e,sql.ErrNoRows){return out,e};return out,nil
}
func(s *SpadesMatches)SocialHistory(ctx context.Context,viewer,id string)(SpadesHistory,error){
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return SpadesHistory{},e};defer tx.Rollback();return spadesSocialHistory(ctx,tx,viewer,id)
}
type spadesStatAccumulator struct{out SpadesStats; bids,tricks,absError int;pairs map[string]*SpadesPair}
func(a *spadesStatAccumulator)add(seat int,partner,name string,m sp.MatchSummary)error{
 if seat<0||seat>3||m.Status!="match-complete"||m.WinnerTeam==nil||m.CompletedHands!=len(m.Entries)||m.CompletedHands<1||m.CompletedHands>200||len(m.Scores)!=2||len(m.Bags)!=2{return ErrUnavailable}
 winner,e:=sp.MatchWinner(m.Scores);if e!=nil||winner==nil||*winner!=*m.WinnerTeam{return ErrUnavailable}
 // Validate the canonical score ledger before counting any result.
 last:=m.Entries[len(m.Entries)-1].Dealer
 ledger:=sp.ScoreLedger{Ruleset:sp.Ruleset,Revision:sp.Revision,NextHand:m.CompletedHands+1,LastDealer:&last,Scores:m.Scores,Bags:m.Bags,Entries:m.Entries}
 if sp.ValidateScoreLedger(ledger)!=nil{return ErrUnavailable};for _,entry:=range m.Entries[:len(m.Entries)-1]{w,e:=sp.MatchWinner(entry.Scores);if e!=nil||w!=nil{return ErrUnavailable}}
 won:=*winner==seat%2;a.out.GamesPlayed++;if won{a.out.Wins++;a.out.WinningStreak++;if a.out.WinningStreak>a.out.BestStreak{a.out.BestStreak=a.out.WinningStreak}}else{a.out.Losses++;a.out.WinningStreak=0}
 if partner!=""{p:=a.pairs[partner];if p==nil{p=&SpadesPair{Subject:partner,Name:name};a.pairs[partner]=p};p.Games++;if won{p.Wins++}}
 for _,h:=range m.Entries{a.out.HandsPlayed++;bid,taken:=h.Bids[seat],h.Taken[seat];a.bids+=bid;a.tricks+=taken;diff:=bid-taken;if diff<0{diff=-diff};a.absError+=diff
  b:=h.Breakdown[seat%2];if b.Made&&b.Bid>0{a.out.ContractsFulfilled++};a.out.BagsAccumulated+=b.BagPoints;a.out.BagPenalties+=-b.Penalty/100
  if bid==0{if taken==0{a.out.SuccessfulNil++}else{a.out.FailedNil++}}
 };return nil
}
func(a *spadesStatAccumulator)finish()SpadesStats{
 if a.out.GamesPlayed>0{a.out.WinPercentage=100*float64(a.out.Wins)/float64(a.out.GamesPlayed)}
 if a.out.HandsPlayed>0{n:=float64(a.out.HandsPlayed);a.out.AverageBid=float64(a.bids)/n;a.out.AverageTricks=float64(a.tricks)/n;a.out.BiddingAccuracy=float64(a.absError)/n}
 // Best human partnership: at least three completed matches; wins, win rate, then stable subject.
 for _,p:=range a.pairs{if p.Games<3{continue};b:=a.out.BestPartnership;if b==nil||p.Wins>b.Wins||p.Wins==b.Wins&&(p.Wins*b.Games>b.Wins*p.Games||p.Wins*b.Games==b.Wins*p.Games&&p.Subject<b.Subject){a.out.BestPartnership=p}}
 return a.out
}
func(s *SpadesMatches)Statistics(ctx context.Context,viewer string)(SpadesStats,error){
 a:=spadesStatAccumulator{pairs:map[string]*SpadesPair{}};if !uuid.MatchString(viewer){return a.out,ErrInvalid}
 rows,e:=s.Store.DB.QueryContext(ctx,`SELECT own.seat,COALESCE(peer.subject::text,''),COALESCE(m.display_name,''),r.match_id,r.winner_team,r.result
 FROM bg_account_social.spades_seats own JOIN bg_account_social.spades_results r ON r.match_id=own.match_id
 JOIN bg_account_social.spades_matches mx ON mx.id=r.match_id AND mx.phase='match-complete'
 JOIN bg_account_social.spades_events ev ON ev.match_id=r.match_id AND ev.revision=r.revision
 LEFT JOIN bg_account_social.spades_seats peer ON peer.match_id=own.match_id AND peer.seat=(own.seat+2)%4 AND NOT EXISTS(SELECT 1 FROM bg_account_social.blocks b WHERE (b.blocker=$1 AND b.blocked=peer.subject) OR (b.blocked=$1 AND b.blocker=peer.subject))
 LEFT JOIN bg_account_social.members m ON m.subject=peer.subject WHERE own.subject=$1 ORDER BY ev.accepted_at,r.match_id`,viewer)
 if e!=nil{return a.out,e};for rows.Next(){var seat int;var partner,name,id string;var winner int;var raw []byte;var m sp.MatchSummary;if e=rows.Scan(&seat,&partner,&name,&id,&winner,&raw);e!=nil{rows.Close();return a.out,e};if ctx.Err()!=nil||len(raw)>2<<20||json.Unmarshal(raw,&m)!=nil||m.MatchID!=id||m.WinnerTeam==nil||*m.WinnerTeam!=winner{rows.Close();return a.out,ErrUnavailable};if e=a.add(seat,partner,name,m);e!=nil{rows.Close();return a.out,e}};e=rows.Err();rows.Close();if e!=nil{return a.out,e}
 e=s.Store.DB.QueryRowContext(ctx,"SELECT COALESCE((SELECT enabled FROM bg_account_social.spades_rank_consent WHERE subject=$1),false)",viewer).Scan(&a.out.LeaderboardOptIn);return a.finish(),e
}
func(s *SpadesMatches)RankConsent(ctx context.Context,viewer string,enabled bool)error{
 if !uuid.MatchString(viewer){return ErrInvalid};_,e:=s.Store.DB.ExecContext(ctx,"INSERT INTO bg_account_social.spades_rank_consent(subject,enabled) VALUES($1,$2) ON CONFLICT(subject) DO UPDATE SET enabled=EXCLUDED.enabled",viewer,enabled);return e
}
func(s *SpadesMatches)Leaderboard(ctx context.Context,viewer string)([]SpadesRank,error){
 if !uuid.MatchString(viewer){return nil,ErrInvalid}
 // Only completed, public, four-human matches; explicit opt-in and five matches minimum.
 rows,e:=s.Store.DB.QueryContext(ctx,`SELECT s.subject,m.display_name,count(*),count(*) FILTER(WHERE r.winner_team=s.seat%2)
 FROM bg_account_social.spades_results r JOIN bg_account_social.spades_matches x ON x.id=r.match_id AND x.phase='match-complete'
 JOIN bg_account_social.classic_rooms room ON room.id=x.room_id AND room.visibility='public'
 JOIN bg_account_social.spades_seats s ON s.match_id=r.match_id JOIN bg_account_social.spades_rank_consent c ON c.subject=s.subject AND c.enabled
 JOIN bg_account_social.members m ON m.subject=s.subject
 WHERE (SELECT count(*) FROM bg_account_social.spades_seats human WHERE human.match_id=r.match_id AND human.subject IS NOT NULL)=4 AND NOT EXISTS(SELECT 1 FROM bg_account_social.spades_seats bot WHERE bot.match_id=r.match_id AND bot.subject IS NULL)
 AND NOT EXISTS(SELECT 1 FROM bg_account_social.blocks b WHERE (b.blocker=$1 AND b.blocked=s.subject) OR (b.blocked=$1 AND b.blocker=s.subject))
 GROUP BY s.subject,m.display_name HAVING count(*)>=5 ORDER BY count(*) FILTER(WHERE r.winner_team=s.seat%2)::numeric/count(*) DESC,count(*) DESC,s.subject LIMIT 100`,viewer)
 if e!=nil{return nil,e};defer rows.Close();out:=[]SpadesRank{};for rows.Next(){var r SpadesRank;if e=rows.Scan(&r.Subject,&r.Name,&r.Games,&r.Wins);e!=nil{return nil,e};r.WinPercentage=100*float64(r.Wins)/float64(r.Games);out=append(out,r)};return out,rows.Err()
}
func(s *SpadesMatches)RematchVote(ctx context.Context,viewer,id string)(SpadesHistory,error){
 var out SpadesHistory
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return out,e};defer tx.Rollback()
 out,e=spadesSocialHistory(ctx,tx,viewer,id);if e!=nil{return out,e};if out.Phase!="match-complete"||out.Summary==nil{return out,ErrConflict};if out.RematchRoom!=""{return out,nil}
 peers:=[]string{};for _,p:=range out.Seats{if p.Subject!=""{peers=append(peers,p.Subject)}};sort.Strings(peers)
 // Lock in stable order before checking blocks, and never create a room without consent.
 for _,p:=range peers{var locked string;if e=tx.QueryRowContext(ctx,"SELECT subject FROM bg_account_social.members WHERE subject=$1 FOR UPDATE",p).Scan(&locked);e!=nil{return out,e}}
 for i,p:=range peers{for _,q:=range peers[i+1:]{blocked,e:=blockedBetween(ctx,tx,p,q);if e!=nil{return out,e};if blocked{return out,ErrForbidden}}}
 if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.spades_rematch_votes(match_id,subject) VALUES($1,$2) ON CONFLICT DO NOTHING",id,viewer);e!=nil{return out,e}
 if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM bg_account_social.spades_rematch_votes WHERE match_id=$1",id).Scan(&out.RematchVotes);e!=nil{return out,e};out.Voted=true
 if out.RematchVotes==len(peers){
  // Preserve original roster and teams. All humans have explicitly requested this private rematch.
  host:=out.Seats[0].Subject;if host==""{return out,ErrUnavailable}
  var active int;if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM bg_account_social.classic_rooms WHERE host=$1 AND status IN ('open','ready','in_game')",host).Scan(&active);e!=nil{return out,e};if active>=10{return out,ErrConflict}
  room,e:=newID();if e!=nil{return out,e};if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.classic_rooms(id,host,game_id,visibility,seat_count,format,status) VALUES($1,$2,'spades','private',4,'','ready')",room,host);e!=nil{return out,e}
  for _,p:=range out.Seats{ctl:="human";var sub,diff any;if p.Subject!=""{sub=p.Subject}else{ctl="bot";diff=p.Difficulty};if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.classic_room_seats(room_id,seat_index,controller,subject,difficulty,team) VALUES($1,$2,$3,$4,$5,$6)",room,p.Seat,ctl,sub,diff,p.Seat%2);e!=nil{return out,e}}
  if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.spades_rematches(match_id,room_id) VALUES($1,$2)",id,room);e!=nil{return out,e};out.RematchRoom=room
 };if e=tx.Commit();e!=nil{return out,e};return out,nil
}
func(s *SpadesMatches)Share(ctx context.Context,viewer,id string,xp *Contributions)(string,error){
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return "",e};defer tx.Rollback();h,e:=spadesSocialHistory(ctx,tx,viewer,id);if e!=nil{return "",e};if h.Phase!="match-complete"||h.Summary==nil||h.Summary.WinnerTeam==nil{return "",ErrConflict}
 var existing string;e=tx.QueryRowContext(ctx,"SELECT post_id FROM bg_account_social.spades_shares WHERE match_id=$1 AND subject=$2",id,viewer).Scan(&existing);if e==nil{return existing,nil};if !errors.Is(e,sql.ErrNoRows){return "",e}
 var locked string;if e=tx.QueryRowContext(ctx,"SELECT subject FROM bg_account_social.members WHERE subject=$1 FOR UPDATE",viewer).Scan(&locked);e!=nil{return "",e}
 p,e:=newID();if e!=nil{return "",e};m:=h.Summary;team:=h.Seat%2;outcome:="lost";if *m.WinnerTeam==team{outcome="won"}
 body:=fmt.Sprintf("I %s a completed BongGoggles Spades partnership match, %d to %d, over %d hands. Play Spades on BongGoggles!",outcome,m.Scores[team],m.Scores[1-team],m.CompletedHands)
 if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.posts(id,author,body) VALUES($1,$2,$3)",p,viewer,body);e!=nil{return "",e}
 // Same canonical feed/XP policy as other user-published posts, no direct game reward.
 if xp!=nil{if e=xp.grant(ctx,tx,viewer,"post",p,body,false);e!=nil{return "",e}}
 if _,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.spades_shares(match_id,subject,post_id) VALUES($1,$2,$3)",id,viewer,p);e!=nil{return "",e};if e=tx.Commit();e!=nil{return "",e};return p,nil
}
type SpadesMessage struct{Sequence int64 `json:"sequence"`; Sender string `json:"sender"`; Name string `json:"name"`; Body string `json:"body"`; CreatedAt time.Time `json:"createdAt"`; Reactions map[string]int `json:"reactions"`}
type SpadesChatAction struct{Action string `json:"action"`; RequestID string `json:"requestId,omitempty"`; Body string `json:"body,omitempty"`; Sequence int64 `json:"sequence,omitempty"`; Emoji string `json:"emoji,omitempty"`; Reason string `json:"reason,omitempty"`; Target string `json:"target,omitempty"`}
func(s *SpadesMatches)Chat(ctx context.Context,viewer,room string,a *SpadesChatAction)([]SpadesMessage,error){
 if !uuid.MatchString(viewer)||!uuid.MatchString(room){return nil,ErrInvalid}
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return nil,e};defer tx.Rollback()
 if e=classicChatAuthorize(ctx,tx,viewer,room);e!=nil{return nil,e}
 var game,host string;if e=tx.QueryRowContext(ctx,"SELECT game_id,host FROM bg_account_social.classic_rooms WHERE id=$1",room).Scan(&game,&host);e!=nil{return nil,e};if game!="spades"{return nil,ErrNotFound}
 if a!=nil{
  if a.Action=="send"{
   if !uuid.MatchString(a.RequestID)||!safeText(a.Body,500,false)||a.Sequence!=0||a.Emoji!=""||a.Reason!=""||a.Target!=""{return nil,ErrInvalid}
   var prior string;e=tx.QueryRowContext(ctx,"SELECT body FROM bg_account_social.spades_chat WHERE room_id=$1 AND sender=$2 AND request_id=$3",room,viewer,a.RequestID).Scan(&prior)
   if e==nil&&prior!=a.Body{return nil,ErrConflict};if errors.Is(e,sql.ErrNoRows){_,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.spades_chat(room_id,sequence,sender,request_id,body) SELECT $1,COALESCE(MAX(sequence),0)+1,$2,$3,$4 FROM bg_account_social.spades_chat WHERE room_id=$1",room,viewer,a.RequestID,a.Body)};if e!=nil{return nil,e}
  }else{
   if a.Sequence<1||a.Body!=""||a.RequestID!=""||a.Target!=""{return nil,ErrInvalid}
   var sender string;e=tx.QueryRowContext(ctx,"SELECT m.sender FROM bg_account_social.spades_chat m WHERE room_id=$1 AND sequence=$2 AND NOT EXISTS(SELECT 1 FROM bg_account_social.spades_chat_hidden h WHERE h.room_id=m.room_id AND h.sequence=m.sequence)",room,a.Sequence).Scan(&sender);if errors.Is(e,sql.ErrNoRows){return nil,ErrNotFound};if e!=nil{return nil,e}
   blocked,e:=blockedBetween(ctx,tx,viewer,sender);if e!=nil{return nil,e};if blocked{return nil,ErrNotFound}
   switch a.Action{
   case "react":if !map[string]bool{"👍":true,"❤️":true,"😂":true,"👏":true,"♠️":true}[a.Emoji]||a.Reason!=""{return nil,ErrInvalid};_,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.spades_reactions(room_id,sequence,actor,emoji) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING",room,a.Sequence,viewer,a.Emoji)
   case "report":if !safeText(a.Reason,120,false)||a.Emoji!=""||sender==viewer{return nil,ErrInvalid};_,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.spades_chat_reports(room_id,sequence,actor,reason) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING",room,a.Sequence,viewer,a.Reason)
   case "hide":if a.Emoji!=""||a.Reason!=""{return nil,ErrInvalid};if sender!=viewer&&host!=viewer{return nil,ErrForbidden};_,e=tx.ExecContext(ctx,"INSERT INTO bg_account_social.spades_chat_hidden(room_id,sequence,actor) VALUES($1,$2,$3) ON CONFLICT DO NOTHING",room,a.Sequence,viewer)
   default:return nil,ErrInvalid
   };if e!=nil{return nil,e}
  }
 }
 rows,e:=tx.QueryContext(ctx,`SELECT m.sequence,m.sender,p.display_name,m.body,m.created_at,
 COALESCE((SELECT jsonb_object_agg(q.emoji,q.n) FROM (SELECT r.emoji,count(*) n FROM bg_account_social.spades_reactions r WHERE r.room_id=m.room_id AND r.sequence=m.sequence AND NOT EXISTS(SELECT 1 FROM bg_account_social.blocks b WHERE (b.blocker=$2 AND b.blocked=r.actor) OR (b.blocked=$2 AND b.blocker=r.actor)) GROUP BY r.emoji) q),'{}'::jsonb)
 FROM bg_account_social.spades_chat m JOIN bg_account_social.members p ON p.subject=m.sender
 WHERE m.room_id=$1 AND NOT EXISTS(SELECT 1 FROM bg_account_social.spades_chat_hidden h WHERE h.room_id=m.room_id AND h.sequence=m.sequence)
 AND NOT EXISTS(SELECT 1 FROM bg_account_social.blocks b WHERE (b.blocker=$2 AND b.blocked=m.sender) OR (b.blocked=$2 AND b.blocker=m.sender))
 ORDER BY m.sequence DESC LIMIT 50`,room,viewer);if e!=nil{return nil,e};out:=[]SpadesMessage{};for rows.Next(){var m SpadesMessage;var raw []byte;if e=rows.Scan(&m.Sequence,&m.Sender,&m.Name,&m.Body,&m.CreatedAt,&raw);e!=nil{rows.Close();return nil,e};if json.Unmarshal(raw,&m.Reactions)!=nil{rows.Close();return nil,ErrUnavailable};out=append(out,m)};e=rows.Err();rows.Close();if e!=nil{return nil,e};sort.Slice(out,func(i,j int)bool{return out[i].Sequence<out[j].Sequence});if e=tx.Commit();e!=nil{return nil,e};return out,nil
}

func spadesVerifyReview(ledger sp.ScoreLedger,h sp.HandReview)(sp.ScoreLedger,error){
 fail:=func()(sp.ScoreLedger,error){return sp.ScoreLedger{},ErrUnavailable}
 if len(h.Bids)!=4||len(h.Tricks)!=13{return fail()}
 b,e:=sp.NewBidding(sp.Deal{Ruleset:sp.Ruleset,Revision:sp.Revision,Dealer:h.Dealer,FirstSeat:(h.Dealer+1)%4,Hands:h.OriginalHands});if e!=nil{return fail()}
 for i:=0;i<4;i++{seat:=(h.Dealer+1+i)%4;b,e=sp.ConfirmBid(b,seat,h.Bids[seat]);if e!=nil{return fail()}}
 t,e:=sp.NewTrickPlay(b);if e!=nil{return fail()}
 for _,tr:=range h.Tricks{if len(tr.Plays)!=4{return fail()};for _,p:=range tr.Plays{t,e=sp.PlayCard(t,p.Seat,p.Card);if e!=nil{return fail()}}}
 done,e:=sp.CompleteHand(ledger,h.HandNumber,t);if e!=nil||!reflect.DeepEqual(done.Review,h){return fail()};return done.Ledger,nil
}
