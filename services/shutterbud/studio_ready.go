package shutterbud
import("context";"database/sql")
func StudioReady(ctx context.Context,db *sql.DB)error{
 columns:=map[string][]string{
  "studio_business":{"subject","merchant","label","enabled"},
  "studio_offers":{"id","creator","kind","title","price","days","enabled"},
  "studio_premium":{"id","offer_id","title","body","enabled","image","created_at"},
  "studio_orders":{"id","offer_id","buyer","seller","payer","payee","merchant","amount","term_days","created_at","expires_at","refund_until","cancelled"},
  "studio_collaborations":{"id","sponsor","creator","campaign","kind","state","created_at"},
 }
 for table,cols:=range columns{
  var read,insert,del,trunc bool;e:=db.QueryRowContext(ctx,"SELECT has_table_privilege(current_user,$1,'SELECT'),has_table_privilege(current_user,$1,'INSERT'),has_table_privilege(current_user,$1,'DELETE'),has_table_privilege(current_user,$1,'TRUNCATE')","shutterbud."+table).Scan(&read,&insert,&del,&trunc)
  if e!=nil{return e};if !read||!insert||del||trunc{return ErrInvalid}
  for _,col:=range cols{var allowed bool;e=db.QueryRowContext(ctx,"SELECT has_column_privilege(current_user,$1,$2,'UPDATE')","shutterbud."+table,col).Scan(&allowed);if e!=nil{return e}
   want:=(table=="studio_business"&&(col=="label"||col=="enabled"))||(table=="studio_offers"&&(col=="title"||col=="enabled"))||(table=="studio_premium"&&(col=="title"||col=="body"||col=="image"||col=="enabled"))||(table=="studio_orders"&&col=="cancelled")||(table=="studio_collaborations"&&col=="state")
   if allowed!=want{return ErrInvalid}
  }
 };for _,table:=range []string{"posts","visuals"}{var allowed bool;if e:=db.QueryRowContext(ctx,"SELECT has_column_privilege(current_user,$1,\'sponsorship\',\'UPDATE\')","shutterbud."+table).Scan(&allowed);e!=nil{return e};if !allowed{return ErrInvalid}};return nil
}
