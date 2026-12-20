package main
import(
 "context"
 "crypto/rsa"
 "crypto/x509"
 "encoding/base64"
 "encoding/json"
 "encoding/pem"
 "errors"
 "net/http"
 "net/url"
 "os"
 "regexp"
 "time"
 "github.com/420integrated/420-integrated/location/providers"
 "github.com/420integrated/420-integrated/location/providers/osm"
 "github.com/420integrated/420-integrated/rideshare/locationbridge"
)
type config struct{
 Nominatim,OSRM,Tiles,NominatimHealth,OSRMHealth,TilesHealth,UserAgent,Issuer,Kid,Credential,PrivateKey,ProvenanceKey,BoundaryDigest string
 Boundary json.RawMessage
}
func run()error{
 path:=os.Getenv("LIFTD_LOCATION_CONFIG_FILE");if !regexp.MustCompile("^/run/secrets/[A-Za-z0-9_-]+$").MatchString(path){return errors.New("managed configuration required")}
 st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>2097152{return errors.New("managed configuration denied")}
 raw,e:=os.ReadFile(path);if e!=nil{return e};var c config;if json.Unmarshal(raw,&c)!=nil{return errors.New("invalid configuration")}
 // Explicit approved private provider endpoints; never silently use public demo servers.
 for _,s:=range []string{c.Nominatim,c.OSRM,c.Tiles}{u,e:=url.Parse(s);if e!=nil||u.Scheme!="https"||u.Host==""||u.User!=nil||u.RawQuery!=""||u.Fragment!=""||u.Hostname()=="nominatim.openstreetmap.org"||u.Hostname()=="router.project-osrm.org"||u.Hostname()=="tile.openstreetmap.org"{return errors.New("private provider endpoint required")}}
 if c.UserAgent==""{return errors.New("provider identity required")}
 b,e:=locationbridge.NewBoundary(c.Boundary,c.BoundaryDigest);if e!=nil{return e}
 block,_:=pem.Decode([]byte(c.PrivateKey));if block==nil{return errors.New("key required")}
 k,e:=x509.ParsePKCS8PrivateKey(block.Bytes);if e!=nil{return e};key,ok:=k.(*rsa.PrivateKey);if !ok{return errors.New("RSA key required")}
 pk,e:=base64.StdEncoding.DecodeString(c.ProvenanceKey);if e!=nil{return e}
 client:=&http.Client{Timeout:8*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 healthEndpoints:=[]string{c.NominatimHealth,c.OSRMHealth,c.TilesHealth}
 for i,endpoint:=range healthEndpoints{u,e:=url.Parse(endpoint);origin,_:=url.Parse([]string{c.Nominatim,c.OSRM,c.Tiles}[i]);if e!=nil||u.Scheme!="https"||u.Host!=origin.Host||u.User!=nil||u.RawQuery!=""||u.Fragment!=""||u.Path==""||u.Path=="/"{return errors.New("provider health endpoint required")}}
 health:=func(ctx context.Context)error{for _,endpoint:=range healthEndpoints{req,e:=http.NewRequestWithContext(ctx,http.MethodGet,endpoint,nil);if e!=nil{return e};res,e:=client.Do(req);if e!=nil{return e};res.Body.Close();if res.StatusCode!=200{return errors.New("provider unavailable")}};return nil}
 p,e:=osm.New(osm.Config{NominatimBaseURL:c.Nominatim,OSRMBaseURL:c.OSRM,TileBaseURL:c.Tiles,UserAgent:c.UserAgent,HTTPClient:client});if e!=nil{return e}
 a,e:=providers.NewAdapter(p);if e!=nil{return e};g,e:=locationbridge.NewGateway(a,b,key,c.Issuer,c.Kid,c.Credential,pk,health);if e!=nil{return e}
 server:=&http.Server{Addr:"127.0.0.1:8082",Handler:g,ReadHeaderTimeout:3*time.Second,ReadTimeout:10*time.Second,WriteTimeout:10*time.Second,IdleTimeout:10*time.Second,MaxHeaderBytes:8192}
 return server.ListenAndServe()
}
func main(){if run()!=nil{os.Stderr.WriteString("LOCATION_STARTUP_DENIED\n");os.Exit(1)}}
