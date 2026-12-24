package shutterbud
import(
 "context"
 "crypto/hmac"
 "crypto/sha256"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "errors"
 "net/http"
 "strings"
 "time"
)
type RewardSource struct {
 Source string `json:"source"`
 Subject string `json:"subject"`
 Publication string `json:"publication"`
 RootKind string `json:"rootKind"`
 Revision int64 `json:"revision"`
 ConsentRevision int64 `json:"consentRevision"`
 Kind string `json:"kind"`
 PublishedAt int64 `json:"publishedAt"`
 Parts []string `json:"parts"`
 Descriptions []string `json:"descriptions"`
 Captions []string `json:"captionTracks"`
 Article string `json:"article"`
 Media []string `json:"originalMediaSHA256"`
 Normalized []string `json:"normalizedMediaSHA256"`
 Commitments []string `json:"canonicalCommitments"`
 Evidence string `json:"evidence"`
}
func rewardsReady(ctx context.Context,db *sql.DB)error{
 for _,t:=range []string{"reward_requests","reward_consent"}{
  var ok bool;e:=db.QueryRowContext(ctx,"SELECT has_table_privilege(current_user,$1,'SELECT') AND has_table_privilege(current_user,$1,'INSERT') AND NOT has_table_privilege(current_user,$1,'DELETE') AND NOT has_table_privilege(current_user,$1,'TRUNCATE')","shutterbud."+t).Scan(&ok);if e!=nil{return e};if !ok{return ErrInvalid}
 }
 for t,cols:=range map[string][]string{"reward_requests":{"root_kind","publication_id","subject","source_key","requested_at"},"reward_consent":{"subject"},"post_images":{"original_sha256","normalized_sha256","content"},"visual_frames":{"original_sha256","normalized_sha256","content"}}{
  for _,col:=range cols{var allowed bool;e:=db.QueryRowContext(ctx,"SELECT has_column_privilege(current_user,$1,$2,'UPDATE')","shutterbud."+t,col).Scan(&allowed);if e!=nil{return e};if allowed{return ErrInvalid}}
 };return nil
}
func rewardOpaque(key []byte,domain string,value []byte)string{
 m:=hmac.New(sha256.New,key);m.Write([]byte(domain));m.Write([]byte{0});m.Write(value);return "0x"+hex.EncodeToString(m.Sum(nil))
}
func sourceIdentity(key []byte,kind,id string)string{return rewardOpaque(key,"420/SHUTTERBUD/REWARD_SOURCE/V1",[]byte(kind+"\x00"+id))}
func(h *Handler) rewardSource(ctx context.Context,tx *sql.Tx,subject,root,id string)(RewardSource,error){
 v:=RewardSource{Subject:subject,Publication:id,RootKind:root,Media:[]string{},Normalized:[]string{},Commitments:[]string{},Parts:[]string{},Descriptions:[]string{},Captions:[]string{}}
 if h.rewards==nil||h.canonical==nil||!subjectRE.MatchString(id)||(root!="post"&&root!="visual"){return v,ErrInvalid}
 var allowed bool;if e:=tx.QueryRowContext(ctx,"SELECT NOT shutterbud.safety_hidden('account',$1) AND NOT shutterbud.safety_hidden($2,$3)",subject,root,id).Scan(&allowed);e!=nil||!allowed{return v,errDenied}
 required,e:=canonicalRequired(ctx,tx);if e!=nil||!required{return v,errDenied}
 var caption string;var published time.Time
 q:=`SELECT p.revision,p.published_at,p.caption,c.revision FROM shutterbud.posts p JOIN shutterbud.profiles a ON a.subject=p.owner JOIN shutterbud.reward_consent c ON c.subject=p.owner WHERE p.id=$1 AND p.owner=$2 AND p.state='published' AND p.audience='public' AND p.sponsorship='' AND a.status='active' AND a.public AND a.discoverable AND c.enabled AND p.published_at<=clock_timestamp()-interval '24 hours' AND p.published_at>=clock_timestamp()-interval '7 days' AND NOT EXISTS(SELECT 1 FROM shutterbud.collaborators x WHERE x.post_id=p.id)`
 if root=="visual"{q=`SELECT 1,p.published_at,p.caption,c.revision FROM shutterbud.visuals p JOIN shutterbud.profiles a ON a.subject=p.owner JOIN shutterbud.reward_consent c ON c.subject=p.owner WHERE p.id=$1 AND p.owner=$2 AND p.kind='reel' AND p.state='published' AND p.audience='public' AND p.sponsorship='' AND a.status='active' AND a.public AND a.discoverable AND c.enabled AND p.published_at<=clock_timestamp()-interval '24 hours' AND p.published_at>=clock_timestamp()-interval '7 days'`}
 if e=tx.QueryRowContext(ctx,q,id,subject).Scan(&v.Revision,&published,&caption,&v.ConsentRevision);e!=nil{return v,e}
 v.PublishedAt=published.Unix();if caption!=""{v.Parts=append(v.Parts,caption)}
 q=`SELECT f.slot,'image/png',COALESCE(f.original_sha256,''),COALESCE(f.normalized_sha256,''),f.content,f.alt,'' AS captions,COALESCE(m.commitment,''),COALESCE(m.source_sha256,''),COALESCE(m.sha256,'') FROM shutterbud.post_images f LEFT JOIN shutterbud.canonical_media m ON m.kind='post' AND m.source_id=f.post_id AND m.slot=f.slot AND m.rendition='main' AND m.stage='READY' AND NOT m.withdrawn AND m.subject=$2 WHERE f.post_id=$1 ORDER BY f.slot`
 if root=="visual"{q=`SELECT f.slot,f.mime,COALESCE(f.original_sha256,''),COALESCE(f.normalized_sha256,''),f.content,f.alt,f.captions,COALESCE(m.commitment,''),COALESCE(m.source_sha256,''),COALESCE(m.sha256,'') FROM shutterbud.visual_frames f LEFT JOIN shutterbud.canonical_media m ON m.kind='visual' AND m.source_id=f.visual_id AND m.slot=f.slot AND m.rendition='main' AND m.stage='READY' AND NOT m.withdrawn AND m.subject=$2 WHERE f.visual_id=$1 ORDER BY f.slot`}
 rows,e:=tx.QueryContext(ctx,q,id,subject);if e!=nil{return v,e};defer rows.Close()
 seen:=map[string]bool{}
 for rows.Next(){var slot int;var mime,raw,norm,alt,captions,commit,source,main string;var data []byte
  if e=rows.Scan(&slot,&mime,&raw,&norm,&data,&alt,&captions,&commit,&source,&main);e!=nil{return v,e}
  if slot!=len(v.Media)+1||len(v.Media)>=10||!rewardHash.MatchString("0x"+raw)||seen[raw]||norm!=digestVisual(data)||source!=norm||main!=norm||commit==""||(root=="post"&&mime!="image/png")||(root=="visual"&&mime!="video/webm"){return v,errDenied}
  seen[raw]=true;v.Media=append(v.Media,raw);v.Normalized=append(v.Normalized,norm);v.Commitments=append(v.Commitments,commit)
  // Alt text and caption tracks are included in the independently reviewed
  // evidence commitment; they cannot earn separate rewards.
  v.Descriptions=append(v.Descriptions,alt);v.Captions=append(v.Captions,captions)
 };if e=rows.Err();e!=nil{return v,e};rows.Close()
 switch{case root=="post"&&len(v.Media)==1:v.Kind="PHOTO";case root=="post"&&len(v.Media)>1:v.Kind="CAROUSEL";case root=="visual"&&len(v.Media)==1:v.Kind="REEL";default:return v,errDenied}
 if e=requireCanonicalFrames(ctx,tx,root,id,h.canonical);e!=nil{return v,e}
 if e=tx.QueryRowContext(ctx,"SELECT source_key FROM shutterbud.reward_requests WHERE root_kind=$1 AND publication_id=$2 AND subject=$3",root,id,subject).Scan(&v.Source);e!=nil{return v,e}
 if v.Source!=sourceIdentity(h.rewards.SourceKey,root,id){return v,ErrInvalid}
 raw,e:=json.Marshal(v);if e!=nil{return v,e};v.Evidence=rewardOpaque(h.rewards.EvidenceKey,"420/SHUTTERBUD/REWARD_EVIDENCE/V1",raw)
 return v,nil
}
func(h *Handler) prepareReward(ctx context.Context,subject,root,id string)(RewardSource,error){return h.prepareCommunityReward(ctx,subject,root,id,"")}
func(h *Handler) prepareCommunityReward(ctx context.Context,subject,root,id,community string)(RewardSource,error){
 if h.rewards==nil||h.canonical==nil||!subjectRE.MatchString(id)||(root!="post"&&root!="visual"){return RewardSource{},ErrInvalid}
 tx,e:=socialTx(ctx,h.db);if e!=nil{return RewardSource{},e};defer tx.Rollback()
 if community!=""{var eligible bool;if root!="post"||!subjectRE.MatchString(community){return RewardSource{},ErrInvalid};if e=tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM shutterbud.community_entries e JOIN shutterbud.community_collections c ON c.id=e.collection AND c.state='active' JOIN shutterbud.communities g ON g.id=e.community AND g.access='public' WHERE e.community=$1 AND e.post=$2 AND e.author=$3 AND e.state='visible' AND NOT e.restricted AND shutterbud.community_role(g.id,$3)<>'')`,community,id,subject).Scan(&eligible);e!=nil||!eligible{return RewardSource{},errDenied}}
 table:="posts";if root=="visual"{table="visuals"};var owner string
 if e=tx.QueryRowContext(ctx,"SELECT owner FROM shutterbud."+table+" WHERE id=$1",id).Scan(&owner);e!=nil||owner!=subject{return RewardSource{},errDenied}
 var existing bool;if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.reward_requests WHERE root_kind=$1 AND publication_id=$2)",root,id).Scan(&existing);e!=nil{return RewardSource{},e}
 if !existing{
  if e=boundedCount(ctx,tx,"SELECT count(*) FROM shutterbud.reward_requests WHERE subject=$1 AND requested_at>clock_timestamp()-interval '24 hours'",subject,3);e!=nil{return RewardSource{},e}
  if e=execPub(ctx,tx,"INSERT INTO shutterbud.reward_requests(root_kind,publication_id,subject,source_key) VALUES($1,$2,$3,$4)",root,id,subject,sourceIdentity(h.rewards.SourceKey,root,id));e!=nil{return RewardSource{},e}
 }
 v,e:=h.rewardSource(ctx,tx,subject,root,id);if e!=nil{return v,e};return v,tx.Commit()
}
func(h *Handler) serveRewardSource(w http.ResponseWriter,r *http.Request){
 cfg:=h.rewards;if cfg==nil||r.Method!="POST"||r.URL.RawQuery!=""||r.Header.Get("Origin")!=""||r.Header.Get("Cookie")!=""||len(r.Header.Values("Authorization"))!=1||!hmac.Equal([]byte(r.Header.Get("Authorization")),[]byte("Bearer "+cfg.SourceCredential)){deny(w,403);return}
 var in struct{Source string};if !strict(w,r,&in)||!rewardHash.MatchString(in.Source){deny(w,400);return}
 ctx,cancel:=context.WithTimeout(r.Context(),40*time.Second);defer cancel()
 tx,e:=socialTx(ctx,h.db);if e!=nil{deny(w,503);return};defer tx.Rollback()
 var subject,root,id string;if e=tx.QueryRowContext(ctx,"SELECT subject,root_kind,publication_id::text FROM shutterbud.reward_requests WHERE source_key=$1",in.Source).Scan(&subject,&root,&id);e!=nil{deny(w,404);return}
 v,e:=h.rewardSource(ctx,tx,subject,root,id);if e!=nil{deny(w,403);return};if tx.Commit()!=nil{deny(w,503);return};reply(w,200,v)
}
func(h *Handler) serveRewards(w http.ResponseWriter,r *http.Request,ctx context.Context,subject string)bool{
 const prefix="/api/v1/rewards";if r.URL.Path!=prefix&&!strings.HasPrefix(r.URL.Path,prefix+"/"){return false}
 path:=strings.TrimPrefix(r.URL.Path,prefix)
 if e:=active(ctx,h.db,subject);e!=nil{pubError(w,e);return true}
 if path!=""&&r.URL.RawQuery!=""{deny(w,400);return true}
 cfg:=h.rewards
 switch{
 case path==""&&r.Method=="GET":
  q,ok:=queryFields(r,"after","kind");after,kind:=q.Get("after"),q.Get("kind");if !ok||(after==""&&kind!="")||(after!=""&&(!subjectRE.MatchString(after)||(kind!="post"&&kind!="visual"))){deny(w,400);return true};if after==""{after="00000000-0000-0000-0000-000000000000"}
  var enabled bool;var revision int64;e:=h.db.QueryRowContext(ctx,"SELECT enabled,revision FROM shutterbud.reward_consent WHERE subject=$1",subject).Scan(&enabled,&revision)
  if e!=nil&&!errors.Is(e,sql.ErrNoRows){dbError(w,e);return true}
  if cfg==nil{reply(w,200,map[string]any{"available":false,"consent":enabled,"canRequest":false});return true}
  var next,nextKind string;history,e:=h.rewardHistory(ctx,subject,after,kind,&next,&nextKind);if e!=nil{deny(w,503);return true}
  reply(w,200,map[string]any{"available":true,"canRequest":h.canonical!=nil,"consent":enabled,"chainId":cfg.ChainID,"genesisHash":cfg.GenesisHash,"codeSHA256":cfg.CodeSHA256,"admission":cfg.Admission,"distributor":cfg.Distributor,"campaignRegistry":cfg.Campaigns,"pool":cfg.Pool,"explorer":cfg.Explorer,"history":history,"next":next,"nextKind":nextKind})
 case path=="/consent"&&r.Method=="PUT":
  var in struct{Enabled *bool};if !strict(w,r,&in)||in.Enabled==nil{deny(w,400);return true};if *in.Enabled&&(cfg==nil||h.canonical==nil){deny(w,503);return true}
  tx,e:=socialTx(ctx,h.db);if e!=nil{dbError(w,e);return true};defer tx.Rollback()
  if e=active(ctx,tx,subject);e!=nil{pubError(w,e);return true}
  if e=execPub(ctx,tx,`INSERT INTO shutterbud.reward_consent(subject,enabled) VALUES($1,$2) ON CONFLICT(subject) DO UPDATE SET enabled=EXCLUDED.enabled,revision=shutterbud.reward_consent.revision+1,changed_at=clock_timestamp()`,subject,*in.Enabled);e!=nil{dbError(w,e);return true};if e=tx.Commit();e!=nil{dbError(w,e);return true};reply(w,200,map[string]bool{"updated":true})
 case path=="/request"&&r.Method=="POST":
  var in struct{RootKind,Publication string};if cfg==nil||h.canonical==nil{deny(w,503);return true};if !strict(w,r,&in){deny(w,400);return true}
  v,e:=h.prepareReward(ctx,subject,in.RootKind,in.Publication);if e!=nil{deny(w,403);return true};reply(w,200,map[string]any{"source":v.Source,"kind":v.Kind,"status":"review-required"})
 case path=="/limits"&&r.Method=="GET":
  if cfg==nil{deny(w,503);return true};v,e:=cfg.limits(ctx);if e!=nil{deny(w,503);return true};reply(w,200,v)
 case path=="/campaign"&&r.Method=="POST":
  var in struct{Campaign string};if cfg==nil{deny(w,503);return true};if !strict(w,r,&in)||!rewardHash.MatchString(in.Campaign){deny(w,400);return true};v,e:=cfg.campaignProjection(ctx,in.Campaign);if e!=nil{deny(w,503);return true};reply(w,200,v)
 default:deny(w,405)
 };return true
}
