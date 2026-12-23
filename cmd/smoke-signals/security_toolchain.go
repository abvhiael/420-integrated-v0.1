package main
import("go/version";"regexp")
const securityToolchain="go1.26.12"
var stableGoVersion=regexp.MustCompile("^go[0-9]+\\.[0-9]+\\.[0-9]+$")
func validSecurityToolchain(v string)bool{return stableGoVersion.MatchString(v)&&version.IsValid(v)&&version.Compare(v,securityToolchain)>=0}
