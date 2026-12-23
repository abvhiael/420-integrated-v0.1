package travelapp

import (
 "net/http"
 "os"
 "strings"
 "time"

 "github.com/420integrated/420-integrated/genesis/svc2/sdk"
 "github.com/420integrated/420-integrated/services/complianceauth"
 "github.com/420integrated/420-integrated/location/doobrpresence"
)

// PublicTravelHandler is the normal Travel server entrypoint. It enables the
// public map/list UX but never turns on Identity, Trips, claims, sharing, or
// verified reviews merely because environment variables are present.
func PublicTravelHandler() http.Handler {
 base:=strings.TrimSpace(os.Getenv("TRAVEL_PUBLIC_SERVICE_URL"))
 regional,_:=doobrpresence.FromEnv(os.Getenv)
 var next http.Handler
 if base=="" {next=WithDOOBrCoverage(HandlerWithNearbyMap(nil),regional)}else{next=WithDOOBrCoverage(HandlerWithNearbyMap(sdk.Client{BaseURL:base,HTTP:&http.Client{Timeout:4*time.Second}}),regional)}
 origin:=strings.TrimSpace(os.Getenv("TRAVEL_COMPLIANCE_ORIGIN"))
 if origin==""{return WithReviewedGuidance(next,nil)}
 return WithReviewedGuidance(next,complianceauth.C051Client{BaseURL:origin,ApprovedOrigin:origin,HTTP:&http.Client{Timeout:5*time.Second}})
}
