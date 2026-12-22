//go:build ss07_canonical_fixture

package storage

import "net/http"

// SS07FixtureTransport exists ONLY in the explicit local integration build.
// The fixture's assignment is read from the ABI fixture by the caller. It
// exercises the actual provider HTTP handler, durable FileStore and Runtime;
// it does not assert deployed contract, provider or economic authority.
func SS07FixtureTransport(a Assignment,dir,read,write string)(http.Handler,*Runtime,error){
 projection:=&StorageProjection{snapshots:map[string]AssignmentSnapshot{a.AgreementID:{Assignment:a}}}
 store,e:=OpenFileStore(dir);if e!=nil{return nil,nil,e}
 runtime,e:=NewRuntime(a.NodeID,32*1024*1024,store,projection,nil);if e!=nil{return nil,nil,e}
 service:=&Service{cfg:ServiceConfig{NodeID:a.NodeID,ReadAuthToken:read,WriteAuthToken:write},projection:projection,runtime:runtime,status:ServiceStatus{Ready:true}}
 return NewTransportHandler(service),runtime,nil
}
