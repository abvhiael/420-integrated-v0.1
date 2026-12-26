package main
import "errors"
// CA-05 is explicitly restricted; production requires a later release milestone.
func authorizeCanastaMode(mode string,rooms bool)error{if mode==""{return nil};if mode!="restricted-acceptance"||!rooms{return errors.New("CA-05 Canasta activation is not authorized")};return nil}
