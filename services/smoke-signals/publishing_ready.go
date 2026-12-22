package smokesignals
import("context";"database/sql")
func PublishingReady(ctx context.Context,db *sql.DB)error{
 // Require least-privileged grants and fail closed if journal/follow authority
 // or immutable publication identity can be altered by the runtime role.
 for _,table:=range []string{"publications","publication_versions","publication_commands","publication_events","publication_outbox","accepted_followers"}{
  full:="smoke_signals."+table
  var read,insert,update,del,trunc bool
  e:=db.QueryRowContext(ctx,"SELECT has_table_privilege(current_user,$1,'SELECT'),has_any_column_privilege(current_user,$1,'INSERT'),has_any_column_privilege(current_user,$1,'UPDATE'),has_table_privilege(current_user,$1,'DELETE'),has_table_privilege(current_user,$1,'TRUNCATE')",full).Scan(&read,&insert,&update,&del,&trunc)
  if e!=nil{return e}
  if !read||del||trunc||insert!=(table!="accepted_followers")||update!=(table=="publications"||table=="publication_versions"){return ErrSignalForbidden}
 }
 for _,entry:=range []struct{table string;allowed,denied []string}{
  {"publications",[]string{"parts","audience","state","revision","updated_at","scheduled_at","published_at"},[]string{"id","author","parent_id","parent_part","depth","created_at"}},
  {"publication_versions",[]string{"parts"},[]string{"publication_id","revision","audience","state","recorded_at"}},
 }{
  for _,group:=range []struct{cols []string;want bool}{{entry.allowed,true},{entry.denied,false}}{
   for _,col:=range group.cols{var ok bool;if e:=db.QueryRowContext(ctx,"SELECT has_column_privilege(current_user,$1,$2,'UPDATE')","smoke_signals."+entry.table,col).Scan(&ok);e!=nil{return e};if ok!=group.want{return ErrSignalForbidden}}
  }
 }
 var ok bool
 if e:=db.QueryRowContext(ctx,"SELECT has_sequence_privilege(current_user,'smoke_signals.publication_events_sequence_seq','USAGE') AND NOT has_sequence_privilege(current_user,'smoke_signals.publication_events_sequence_seq','UPDATE')").Scan(&ok);e!=nil{return e};if !ok{return ErrSignalForbidden}
 return nil
}
