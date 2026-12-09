package social
import "testing"
func TestBackgammonFoundation(t *testing.T){
 p:=InitialBackgammonPosition()
 if p.Validate()!=nil||p.Points[23]!=2||p.Points[12]!=5||p.Points[7]!=3||p.Points[5]!=5||p.Points[0]!=-2||p.Points[11]!=-5||p.Points[16]!=-3||p.Points[18]!=-5 {t.Fatal("invalid initial position")}
 p.Bar[0]++
 if p.Validate()==nil {t.Fatal("checker conservation violated")}
 if !classicSeatsValid(BackgammonGameID,2)||classicSeatsValid(BackgammonGameID,3){t.Fatal("wrong seat limits")}
}
