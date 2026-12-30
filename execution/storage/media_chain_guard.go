package storage

import (
 "context"
 "strconv"
 "strings"
)

// VerifyMediaChain checks the RPC chain before a scoped Media operation.
// This is a read-only guard, not a new signing or Resource authority.
func(r RPCBackend) VerifyMediaChain(ctx context.Context,expected uint64)error{
 if expected==0{return ErrInvalidChainState}
 var raw string
 if e:=r.call(ctx,"eth_chainId",[]interface{}{},&raw);e!=nil{return e}
 if !strings.HasPrefix(raw,"0x")||len(raw)<3||len(raw)>18{return ErrInvalidChainState}
 n,e:=strconv.ParseUint(raw[2:],16,64)
 if e!=nil||n!=expected{return ErrInvalidChainState};return nil
}
