package social
import("testing";"time")
func TestRS8BotPresentationDelay(t *testing.T){
 for _,c:=range []struct{rolls int;move string;want time.Duration}{{0,"roll",3750*time.Millisecond},{1,"roll",2250*time.Millisecond},{1,"hold",1250*time.Millisecond},{3,"score",1250*time.Millisecond}}{
 if got:=rsBotPresentationDelay(RuleFrame{},rsState{Rolls:c.rolls},rsMove{Type:c.move});got!=c.want{t.Fatalf("%s got %s want %s",c.move,got,c.want)}
 }
}
