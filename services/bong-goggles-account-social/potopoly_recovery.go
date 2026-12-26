package social

import (
 "bytes"
 "compress/gzip"
 "context"
 "database/sql"
 "encoding/json"
 "io"
 "log"
)

const pt13SnapshotLimit=4<<20

func pt13Pack(raw []byte)([]byte,error){
 if len(raw)==0||len(raw)>pt13SnapshotLimit{return nil,ErrUnavailable}
 var b bytes.Buffer
 z,e:=gzip.NewWriterLevel(&b,gzip.BestSpeed);if e!=nil{return nil,e}
 if _,e=z.Write(raw);e!=nil{return nil,e};if e=z.Close();e!=nil{return nil,e}
 if b.Len()>4259840{return nil,ErrUnavailable};return b.Bytes(),nil
}
func pt13Unpack(encoding string,blob,digest []byte)([]byte,error){
 var raw []byte
 switch encoding{
 case "raw":raw=blob
 case "gzip":
  z,e:=gzip.NewReader(bytes.NewReader(blob));if e!=nil{return nil,ErrUnavailable}
  raw,e=io.ReadAll(io.LimitReader(z,pt13SnapshotLimit+1));closeErr:=z.Close();if e!=nil||closeErr!=nil{return nil,ErrUnavailable}
 default:return nil,ErrUnavailable
 }
 if len(raw)==0||len(raw)>pt13SnapshotLimit||!bytes.Equal(ptDigest(raw),digest){return nil,ErrUnavailable};return raw,nil
}
func pt13Checkpoint(ctx context.Context,tx *sql.Tx,id string,revision int64,expected []byte,primary []byte)([]byte,error){
 var blob,digest []byte;var encoding string
 e:=tx.QueryRowContext(ctx,"SELECT encoding,snapshot,digest FROM bg_account_social.potopoly_checkpoints WHERE room_id=$1 AND revision=$2",id,revision).Scan(&encoding,&blob,&digest)
 if e!=nil||!bytes.Equal(expected,digest){return nil,ErrUnavailable}
 recovered,e:=pt13Unpack(encoding,blob,digest);if e!=nil{return nil,e}
 if !bytes.Equal(primary,recovered){log.Printf("potopoly: recovered exact checkpoint for room %s revision %d",id,revision)}
 return recovered,nil
}
type pt13Money struct{
 Players []struct{Cash int64 `json:"cash"`} `json:"players"`
 Pot int64 `json:"pot"`
 PotBills []int64 `json:"potBills"`
}
type pt13Account struct{Cash int64 `json:"cash"`; Bills []int64 `json:"bills"`}
func pt13Bills(cash int64)[]int64{
 out:=make([]int64,6);for i,n:=range []int64{500,100,25,10,5,1}{out[i]=cash/n;cash%=n};return out
}
func pt13Financial(prior,current json.RawMessage)([]byte,error){
 // Opening and closing balances, not invented individual transfer amounts.
 // The canonical command and full snapshots preserve assets, cards and debt.
 var before,after pt13Money
 if len(prior)>0&&json.Unmarshal(prior,&before)!=nil{return nil,ErrUnavailable}
 if len(current)>0&&json.Unmarshal(current,&after)!=nil{return nil,ErrUnavailable}
 encode:=func(s pt13Money)(map[string]any,error){
  if s.Pot<0{return nil,ErrUnavailable};accounts:=[]pt13Account{}
  for _,p:=range s.Players{if p.Cash<0{return nil,ErrUnavailable};accounts=append(accounts,pt13Account{p.Cash,pt13Bills(p.Cash)})}
  bills:=s.PotBills;if bills==nil{bills=make([]int64,6)}
  if len(bills)!=6{return nil,ErrUnavailable};var sum int64;for i,n:=range []int64{500,100,25,10,5,1}{if bills[i]<0{return nil,ErrUnavailable};sum+=n*bills[i]};if sum!=s.Pot{return nil,ErrUnavailable}
  return map[string]any{"players":accounts,"pot":s.Pot,"potBills":bills},nil
 }
 b,e:=encode(before);if e!=nil{return nil,e};a,e:=encode(after);if e!=nil{return nil,e}
 return json.Marshal(map[string]any{"before":b,"after":a})
}
func pt13Write(ctx context.Context,tx *sql.Tx,r potopolyRoom,raw,digest []byte,previous json.RawMessage)error{
 blob,e:=pt13Pack(raw);if e!=nil{return e};financial,e:=pt13Financial(previous,r.State);if e!=nil{return e}
 roster,e:=json.Marshal(r.Seats);if e!=nil{return e};var match any;if r.MatchID!=""{match=r.MatchID}
 _,e=tx.ExecContext(ctx,`INSERT INTO bg_account_social.potopoly_checkpoints(room_id,revision,match_id,digest,encoding,snapshot,roster,financial) VALUES($1,$2,$3,$4,'gzip',$5,$6::jsonb,$7::jsonb)`,r.ID,r.Revision,match,digest,blob,string(roster),string(financial));return e
}
func(s *Store) ReadyPotopolyRecovery(ctx context.Context)error{
 var ok bool;e:=s.DB.QueryRowContext(ctx,`SELECT has_table_privilege(current_user,'bg_account_social.potopoly_checkpoints','SELECT') AND has_table_privilege(current_user,'bg_account_social.potopoly_checkpoints','INSERT') AND NOT has_any_column_privilege(current_user,'bg_account_social.potopoly_checkpoints','UPDATE') AND NOT has_table_privilege(current_user,'bg_account_social.potopoly_checkpoints','DELETE,TRUNCATE')`).Scan(&ok);if e!=nil{return e};if !ok{return ErrUnavailable};return nil
}
