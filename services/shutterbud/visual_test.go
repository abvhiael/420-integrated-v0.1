package shutterbud
import "testing"
func TestSB06CaptionsValidation(t *testing.T){
 good:="WEBVTT\n\n00:00.000 --> 00:01.000\n[Silent]\n"
 if !validateCaptions(good,1000){t.Fatal("valid captions rejected")}
 for _,bad:=range []string{"",good+"\n00:00.500 --> 00:01.000\nOverlap\n","WEBVTT\n\n00:00.000 --> 00:01.001\nPast end","WEBVTT\n\n00:01.000 --> 00:00.000\nBackward"}{if validateCaptions(bad,1000){t.Fatal("invalid captions accepted",bad)}}
}
