package smokesignals
import("context";"database/sql")
// Operator: SELECT,INSERT,DELETE on relationship/preference/engagement tables;
// SELECT,INSERT only on social_commands. No UPDATE or TRUNCATE.
func SocialReady(ctx context.Context,db *sql.DB)error{
 for _,table:=range []string{"accepted_followers","follow_requests","blocks","mutes","muted_terms","engagement","social_commands"}{
 var read,insert,update,del,trunc bool
 e:=db.QueryRowContext(ctx,"SELECT has_table_privilege(current_user,$1,'SELECT'),has_table_privilege(current_user,$1,'INSERT'),has_any_column_privilege(current_user,$1,'UPDATE'),has_table_privilege(current_user,$1,'DELETE'),has_table_privilege(current_user,$1,'TRUNCATE')","smoke_signals."+table).Scan(&read,&insert,&update,&del,&trunc)
 if e!=nil{return e};if !read||!insert||update||trunc||del!=(table!="social_commands"){return ErrSignalForbidden}
 };return nil
}
