package security
import("context";"regexp";"strings")
// Constructed only from trusted operator configuration, never session or
// request data. Empty configuration grants no moderator authority.
type ModeratorAllowlist struct{wallets map[string]bool}
func NewModeratorAllowlist(wallets []string)(*ModeratorAllowlist,error){
 if len(wallets)>128{return nil,ErrInvalidModeration}
 m:=&ModeratorAllowlist{wallets:map[string]bool{}}
 re:=regexp.MustCompile("^0x[0-9a-f]{40}$")
 for _,w:=range wallets{if !re.MatchString(w)||w=="0x"+strings.Repeat("0",40)||m.wallets[w]{return nil,ErrInvalidModeration};m.wallets[w]=true}
 return m,nil
}
func(m *ModeratorAllowlist) Contains(w string)bool{return m!=nil&&m.wallets[w]}
func(m *ModeratorAllowlist) CanModerate(ctx context.Context,w string)(bool,error){if e:=ctx.Err();e!=nil{return false,e};return m.Contains(w),nil}
