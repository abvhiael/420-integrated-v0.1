package storage

import (
 "bytes"
 "context"
 "encoding/json"
 "io"
 "net/http"
 "strings"
 "time"
)

// PrivateGatewayAuthority delegates live session and exact-object policy
// verification to the independently trusted confidential authorization service.
// That service must enforce canonical case/Wallet scope where applicable.
type PrivateGatewayAuthority struct {
 Endpoint, Token string
 Client *http.Client
}

func (a PrivateGatewayAuthority) AuthorizeGatewayPublicRead(context.Context,GatewayRequest) error { return ErrGatewayUnauthorized }

func (a PrivateGatewayAuthority) AuthorizeGatewayAccess(ctx context.Context, access GatewayAccess, req GatewayRequest) error {
 if access.Mode!=GatewayAccessPrivate || access.Subject=="" || access.SessionID=="" || access.Capability!=GatewayAccessRead || a.Token=="" || !strings.HasPrefix(a.Endpoint,"https://") || ValidateResourceHTTPOrigin(a.Endpoint,a.Token)!=nil {return ErrGatewayUnauthorized}
 if _,err:=CanonicalCacheKey(req.CacheKey);err!=nil||req.CommitmentID==""{return ErrGatewayUnauthorized}
 req.Access=access
 body,err:=json.Marshal(req);if err!=nil{return ErrGatewayUnauthorized}
 client,err:=resourceVerifiedClient(a.Client);if err!=nil{return ErrGatewayUnauthorized}
 ctx,cancel:=context.WithTimeout(ctx,10*time.Second);defer cancel()
 request,err:=http.NewRequestWithContext(ctx,http.MethodPost,a.Endpoint,bytes.NewReader(body));if err!=nil{return ErrGatewayUnauthorized}
 request.Header.Set("Authorization","Bearer "+a.Token)
 request.Header.Set("Content-Type","application/json")
 request.Header.Set("Cache-Control","no-store")
 response,err:=client.Do(request);if err!=nil{return ErrGatewayUnauthorized};defer response.Body.Close()
 if response.StatusCode!=http.StatusOK{return ErrGatewayUnauthorized}
 var decision struct { Allowed bool; Request GatewayRequest; ExpiresAt time.Time }
 decoder:=json.NewDecoder(io.LimitReader(response.Body,16384));decoder.DisallowUnknownFields()
 if decoder.Decode(&decision)!=nil || decoder.Decode(new(interface{}))!=io.EOF || !decision.Allowed || decision.Request!=req{return ErrGatewayUnauthorized}
 now:=time.Now()
 if !decision.ExpiresAt.After(now)||decision.ExpiresAt.After(now.Add(15*time.Minute))||ctx.Err()!=nil{return ErrGatewayUnauthorized}
 return nil
}
