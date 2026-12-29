package main
import "errors"
func authorizeRummyMode(mode string,rooms bool)error{if mode==""||mode=="disabled"{return nil};if mode!="restricted-acceptance"||!rooms{return errors.New("RUM-07 Rummy activation is not authorized")};return nil}
