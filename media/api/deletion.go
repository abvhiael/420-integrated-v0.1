package api

import ("context";"net/http";"time")

// Deletion is distinct from immutable canonical records and from withdrawal.
type DeletionView struct {
 AssetID string `json:"asset_id"`
 OwnerRef string `json:"owner_ref"`
 State string `json:"state"`
 RequestedAt time.Time `json:"requested_at"`
 UpdatedAt time.Time `json:"updated_at"`
 RetainUntil time.Time `json:"retain_until"`
 LegalHold bool `json:"legal_hold"`
 HoldRevision uint64 `json:"hold_revision"`
 OriginalRetired bool `json:"original_retired"`
 DerivativesRetired bool `json:"derivatives_retired"`
 LocalArtifactsRemoved bool `json:"local_artifacts_removed"`
 ImmutableRecordsRetained bool `json:"immutable_records_retained"`
}
type ExportDerivative struct {
 JobID string `json:"job_id"`
 Kind string `json:"kind"`
 SHA256 string `json:"sha256"`
 ObjectID string `json:"object_id"`
 ManifestID string `json:"manifest_id"`
 CommitmentID string `json:"commitment_id"`
 RightsSubject string `json:"rights_subject_id"`
 RightID string `json:"right_id"`
 LicenseID string `json:"license_id"`
 EvidenceSHA256 string `json:"evidence_sha256"`
 ResultRef string `json:"result_ref"`
}
type PublicationExport struct {
 Schema string `json:"schema"`
 ProvenanceStatus string `json:"provenance_status"`
 ChainID uint64 `json:"chain_id"`
 Network string `json:"network"`
 Publication PublicationView `json:"publication"`
 Upload UploadView `json:"upload"`
 Provenance UploadAdmission `json:"provenance"`
 Derivatives []ExportDerivative `json:"derivatives"`
 Deletion DeletionView `json:"deletion"`
}
type DeletionCommand struct{ Version uint64 `json:"version"` }
type RetentionCommand struct{ Hold bool `json:"hold"`; Reason string `json:"reason"`; ExpectedRevision uint64 `json:"expected_revision"` }
type PublicationDeletion interface {
 DeletePublication(context.Context,string,DeletionCommand)(DeletionView,error)
 DeletionStatus(context.Context,string)(DeletionView,error)
 ExportPublication(context.Context,string)(PublicationExport,error)
 SetRetentionHold(context.Context,string,RetentionCommand)(DeletionView,error)
 RetentionStatus(context.Context,string)(DeletionView,error)
}
func(s *Server) handleDeletion(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","private, no-store")
 w.Header().Set("Referrer-Policy","no-referrer")
 if s.Security==nil{s.fail(w,503,CodeUnavailable,"deletion unavailable");return}
 if _,ok:=AuthenticatedActor(r.Context());!ok{s.fail(w,401,CodeUnauthorized,"verified wallet required");return}
 v,ok:=s.videoPublications.(PublicationDeletion);if !ok{s.fail(w,503,CodeUnavailable,"deletion unavailable");return}
 id:=r.PathValue("id");if !publicationID.MatchString(id)||r.URL.RawQuery!=""{s.fail(w,400,CodeInvalidRequest,"invalid publication");return}
 if r.URL.Path=="/v1/publications/"+id+"/export"{out,e:=v.ExportPublication(r.Context(),id);if e!=nil{s.backendError(w,e);return};s.write(w,200,out);return}
 var out DeletionView;var e error
 if r.Method=="GET"{if r.URL.Path=="/v1/publications/"+id+"/hold"{out,e=v.RetentionStatus(r.Context(),id)}else{out,e=v.DeletionStatus(r.Context(),id)}}else{
  raw,x:=readBody(r);if x!=nil{s.fail(w,400,CodeInvalidRequest,"invalid request");return}
  if r.URL.Path=="/v1/publications/"+id+"/hold"{var in RetentionCommand;if decodeStrict(raw,&in)!=nil{s.fail(w,400,CodeInvalidRequest,"invalid hold");return};out,e=v.SetRetentionHold(r.Context(),id,in)
  }else{var in DeletionCommand;if decodeStrict(raw,&in)!=nil||in.Version==0{s.fail(w,400,CodeInvalidRequest,"invalid deletion");return};out,e=v.DeletePublication(r.Context(),id,in)}
 }
 if e!=nil{s.backendError(w,e);return};s.write(w,200,out)
}
