package shutterbud
import "testing"
func TestSB06CaptionsValidation(t *testing.T){
 good:="WEBVTT\n\n00:00.000 --> 00:01.000\n[Silent]\n"
 if !validateCaptions(good,1000){t.Fatal("valid captions rejected")}
 adjacent:="WEBVTT\n\n00:00.000 --> 00:00.500\nFirst cue\n\n00:00.500 --> 00:01.000\nSecond cue\n"
 if !validateCaptions(adjacent,1000){t.Fatal("valid adjacent cues rejected")}
 for _,bad:=range []string{"WEBVTT\n\n00:00.000 --> 00:01.000\n<b>Markup</b>","WEBVTT\n\n00:00.000 --> 00:01.000\nPayload --> arrow","WEBVTT\n\n00:00.000 --> 00:01.000 extra\nText","WEBVTT\n\n00:00.000 --> 00:01.000\n\x00Text","WEBVTT\n\n00:00.000 --> 00:00.000\nZero length"}{if validateCaptions(bad,1000){t.Fatal("invalid cue accepted",bad)}}
 for _,bad:=range []string{"",good+"\n00:00.500 --> 00:01.000\nOverlap\n","WEBVTT\n\n00:00.000 --> 00:01.001\nPast end","WEBVTT\n\n00:01.000 --> 00:00.000\nBackward"}{if validateCaptions(bad,1000){t.Fatal("invalid captions accepted",bad)}}
}
