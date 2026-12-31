package main
import "errors"
func authorizeFortyFivesMode(mode string,rooms bool)error{
 if mode==""||mode=="disabled"{return nil}
 if mode!="restricted-acceptance"||!rooms{return errors.New("FF-08 multiplayer activation is not authorized")}
 return nil
}
