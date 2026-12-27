package dashboard

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/420integrated/420-integrated/grow/assistance"
	"github.com/420integrated/420-integrated/grow/cultivation"
	"github.com/420integrated/420-integrated/grow/harvest"
	"github.com/420integrated/420-integrated/grow/inventory"
	"github.com/420integrated/420-integrated/grow/plants"
	"github.com/420integrated/420-integrated/grow/security"
	"github.com/420integrated/420-integrated/grow/telemetry"
)

type ActionInput struct {
	Operation             string  `json:"operation"`
	FacilityID            string  `json:"facilityId"`
	ZoneID                string  `json:"zoneId"`
	ParentID              string  `json:"parentId"`
	ID                    string  `json:"id"`
	SourceID              string  `json:"sourceId"`
	Label                 string  `json:"label"`
	Kind                  string  `json:"kind"`
	State                 string  `json:"state"`
	Metric                string  `json:"metric"`
	Unit                  string  `json:"unit"`
	Amount                float64 `json:"amount"`
	Reason                string  `json:"reason"`
	Revision              int64   `json:"revision"`
	Jurisdiction          string  `json:"jurisdiction"`
	RequestID             string  `json:"requestId"`
	SubjectID             string  `json:"subjectId"`
	Role                  string  `json:"role"`
	CultivarID            string  `json:"cultivarId"`
	OccurredAt            string  `json:"occurredAt"`
	PublicKey             string  `json:"publicKey"`
	CalibratedAt          string  `json:"calibratedAt"`
	CalibrationDueAt      string  `json:"calibrationDueAt"`
	IntervalSeconds       int     `json:"intervalSeconds"`
	From                  string  `json:"from"`
	To                    string  `json:"to"`
	DestinationID         string  `json:"destinationId"`
	DestinationFacilityID string  `json:"destinationFacilityId"`
	DestinationZoneID     string  `json:"destinationZoneId"`
}

type SQLActions struct{ DB *sql.DB }

func uuidV4() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	const hex = "0123456789abcdef"
	var o [36]byte
	positions := 0
	for i, v := range b {
		if i == 4 || i == 6 || i == 8 || i == 10 {
			o[positions] = '-'
			positions++
		}
		o[positions] = hex[v>>4]
		o[positions+1] = hex[v&15]
		positions += 2
	}
	return string(o[:]), nil
}

func (a SQLActions) grant(r *http.Request, session Session) (security.Grant, error) {
	if a.DB == nil || session.TenantID == "" || session.SubjectID == "" {
		return security.Grant{}, errors.New("no private database")
	}
	tx, err := a.DB.BeginTx(r.Context(), nil)
	if err != nil {
		return security.Grant{}, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(r.Context(), "SELECT set_config('grow.tenant_id',$1,true)", session.TenantID); err != nil {
		return security.Grant{}, err
	}
	var role string
	var facilityID, zoneID sql.NullString
	err = tx.QueryRowContext(r.Context(), `SELECT role,facility_id::text,zone_id::text
FROM grow_private.memberships
WHERE tenant_id=$1::uuid AND subject_id=$2 AND state='ACTIVE'`, session.TenantID, session.SubjectID).
		Scan(&role, &facilityID, &zoneID)
	if err != nil {
		return security.Grant{}, errors.New("active membership required")
	}
	grant := security.Grant{TenantID: session.TenantID, SubjectID: session.SubjectID, Role: security.Role(role), State: security.Active}
	if facilityID.Valid {
		grant.FacilityID = facilityID.String
	}
	if zoneID.Valid {
		grant.ZoneID = zoneID.String
	}
	if err = tx.Commit(); err != nil {
		return security.Grant{}, err
	}
	return grant, nil
}
func (a SQLActions) Execute(r *http.Request, session Session, section string, body json.RawMessage) (ActionResult, error) {
	if a.DB == nil || len(body) > 8192 {
		return ActionResult{}, errors.New("private actions unavailable")
	}
	decoder := json.NewDecoder(strings.NewReader(string(body)))
	decoder.DisallowUnknownFields()
	var in ActionInput
	if err := decoder.Decode(&in); err != nil {
		return ActionResult{}, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return ActionResult{}, errors.New("trailing JSON")
	}
	if in.Operation == "" || len(in.Label) > 160 || len(in.Reason) > 1000 || !tenantUUID.MatchString(in.RequestID) {
		return ActionResult{}, errors.New("invalid private action")
	}
	if section == "administration" || section == "facilities" {
		return ActionResult{}, a.administrative(r, session, section, in)
	}
	if section == "notifications" || section == "advice" && in.Operation != "review" {
		return ActionResult{}, a.localWorkflow(r, session, section, in)
	}
	grant, err := a.grant(r, session)
	if err != nil {
		return ActionResult{}, err
	}
	// Harvest and inventory mutations claim request IDs inside their own
	// database transactions. Failed mutations do not poison retries.
	if section != "harvests" && section != "inventory" {
		// Consume the client request ID durably before any action. A lost response
		// must be reconciled by reading state, never automatically replayed.
		tx, err := a.DB.BeginTx(r.Context(), nil)
		if err != nil {
			return ActionResult{}, err
		}
		defer tx.Rollback()
		if _, err = tx.ExecContext(r.Context(), "SELECT set_config('grow.tenant_id',$1,true)", session.TenantID); err != nil {
			return ActionResult{}, err
		}
		if _, err = tx.ExecContext(r.Context(), `INSERT INTO grow_private.dashboard_action_requests
	(tenant_id,subject_id,request_id) VALUES($1::uuid,$2,$3::uuid)`, session.TenantID, session.SubjectID, in.RequestID); err != nil {
			return ActionResult{}, errors.New("duplicate or unavailable request")
		}
		if err = tx.Commit(); err != nil {
			return ActionResult{}, err
		}
	}
	scope := security.Principal{SubjectID: session.SubjectID, Authenticated: true}
	ctx := r.Context()
	now := time.Now().UTC()
	id := in.RequestID
	switch section {
	case "plants":
		svc := plants.New(plants.SQLStore{DB: a.DB})
		s := plants.Scope{TenantID: session.TenantID, Principal: scope, Membership: grant}
		switch in.Operation {
		case "create":
			_, err = svc.Create(ctx, s, plants.Plant{TenantID: session.TenantID, FacilityID: in.FacilityID,
				ZoneID: in.ZoneID, ID: id, Label: in.Label, State: plants.Stage(in.State), CultivarID: in.CultivarID})
		case "transition":
			_, err = svc.Transition(ctx, s, in.ID, plants.Stage(in.State), in.Revision)
		case "clone":
			_, err = svc.CloneFrom(ctx, s, plants.Plant{TenantID: session.TenantID, FacilityID: in.FacilityID,
				ZoneID: in.ZoneID, ID: id, Label: in.Label, State: plants.Clone}, in.ParentID)
		case "link":
			err = svc.Link(ctx, s, in.ID, in.ParentID, in.Kind)
		default:
			err = errors.New("unsupported plant action")
		}
	case "genetics":
		if in.Operation != "register" {
			err = errors.New("unsupported genetics action")
			break
		}
		svc := plants.New(plants.SQLStore{DB: a.DB})
		err = svc.RegisterCultivar(ctx, plants.Scope{TenantID: session.TenantID, Principal: scope, Membership: grant},
			plants.Cultivar{TenantID: session.TenantID, ID: id, Name: in.Label, Description: in.Reason})
	case "environment":
		store := telemetry.SQLStore{DB: a.DB}
		s := telemetry.Scope{TenantID: session.TenantID, Principal: scope, Membership: grant}
		switch in.Operation {
		case "register":
			key, keyErr := telemetry.DecodePublicKey(in.PublicKey)
			calibrated, calErr := time.Parse(time.RFC3339Nano, in.CalibratedAt)
			due, dueErr := time.Parse(time.RFC3339Nano, in.CalibrationDueAt)
			if keyErr != nil || calErr != nil || dueErr != nil {
				err = telemetry.ErrInvalid
				break
			}
			err = store.Register(ctx, s, telemetry.Sensor{TenantID: session.TenantID, FacilityID: in.FacilityID, ZoneID: in.ZoneID,
				ID: id, EquipmentID: in.SourceID, Label: in.Label, Kind: in.Kind, Unit: in.Unit, PublicKey: key,
				CalibrationReference: in.Reason, CalibratedAt: calibrated, CalibrationDueAt: due, IntervalSeconds: in.IntervalSeconds}, now)
		case "revoke":
			err = store.RevokeSensor(ctx, s, in.ID)
		case "record":
			if len(in.Label) == 0 || len(in.Label) > 121 {
				err = telemetry.ErrInvalid
				break
			}
			occurred := now
			if in.OccurredAt != "" {
				occurred, err = time.Parse(time.RFC3339Nano, in.OccurredAt)
				if err != nil {
					break
				}
			}
			err = telemetry.New(store).Ingest(ctx, s, telemetry.Reading{TenantID: session.TenantID, FacilityID: in.FacilityID,
				ZoneID: in.ZoneID, ObservationID: id, SensorID: "manual:" + in.Label, Kind: in.Kind, Unit: in.Unit,
				Value: in.Amount, MeasuredAt: occurred, Source: "manual"}, now)
		default:
			err = telemetry.ErrInvalid
		}
	case "cultivation":
		if in.Operation != "record" {
			err = errors.New("unsupported cultivation action")
			break
		}
		occurred := now
		if in.OccurredAt != "" {
			occurred, err = time.Parse(time.RFC3339Nano, in.OccurredAt)
			if err != nil {
				break
			}
		}
		svc := cultivation.New(cultivation.SQLStore{DB: a.DB})
		err = svc.Append(ctx, cultivation.Scope{TenantID: session.TenantID, Principal: scope, Grant: grant},
			cultivation.Event{TenantID: session.TenantID, FacilityID: in.FacilityID, ZoneID: in.ZoneID,
				ID: id, Kind: in.Kind, Metric: in.Metric, Unit: in.Unit, Amount: in.Amount, Notes: in.Reason,
				Actor: session.SubjectID, Source: "dashboard-web", IdempotencyKey: in.RequestID, OccurredAt: occurred}, now)
	case "harvests":
		svc := harvest.New(harvest.SQLStore{DB: a.DB})
		s := harvest.Scope{TenantID: session.TenantID, Principal: scope, Grant: grant}
		switch in.Operation {
		case "record":
			occurred := now
			if in.OccurredAt != "" {
				occurred, err = time.Parse(time.RFC3339Nano, in.OccurredAt)
				if err != nil {
					break
				}
			}
			err = svc.Record(ctx, s, harvest.Record{TenantID: session.TenantID, FacilityID: in.FacilityID, ZoneID: in.ZoneID,
				PlantID: in.SourceID, ID: id, WeightGrams: in.Amount, Actor: session.SubjectID,
				Source: "dashboard-web", IdempotencyKey: id, HarvestedAt: occurred}, now)
		case "plan", "export":
			from, e1 := time.Parse(time.RFC3339Nano, in.From)
			to, e2 := time.Parse(time.RFC3339Nano, in.To)
			if e1 != nil || e2 != nil {
				err = harvest.ErrInvalid
				break
			}
			if in.Operation == "plan" {
				err = svc.Plan(ctx, s, harvest.Plan{TenantID: session.TenantID, FacilityID: in.FacilityID, ZoneID: in.ZoneID,
					PlantID: in.SourceID, Actor: session.SubjectID, Source: "dashboard-web", RequestID: id, Start: from, End: to}, now)
			} else {
				out, e := svc.ExportProduction(ctx, s, in.FacilityID, in.ZoneID, from, to, 500)
				if e != nil {
					return ActionResult{}, e
				}
				return ActionResult{CSV: out.CSV, Filename: "grow-harvest.csv"}, nil
			}
		default:
			err = harvest.ErrInvalid
		}
	case "inventory":
		svc := inventory.New(inventory.SQLStore{DB: a.DB})
		s := inventory.Scope{TenantID: session.TenantID, Principal: scope, Grant: grant}
		switch in.Operation {
		case "create":
			err = svc.Create(ctx, s, inventory.Lot{TenantID: session.TenantID, FacilityID: in.FacilityID,
				ZoneID: in.ZoneID, ID: id, Kind: in.Kind, Unit: in.Unit, Label: in.Label, Opening: in.Amount})
		case "adjust":
			err = svc.Apply(ctx, s, inventory.Entry{TenantID: session.TenantID, FacilityID: in.FacilityID,
				ZoneID: in.ZoneID, LotID: in.SourceID, ID: id, Kind: in.Kind, Quantity: in.Amount,
				Reason: in.Reason, Actor: session.SubjectID, Source: "dashboard-web",
				IdempotencyKey: in.RequestID, ReferenceID: in.ParentID, OccurredAt: now}, now)
		case "transfer":
			destEvent, e := uuidV4()
			if e != nil {
				return ActionResult{}, e
			}
			from := inventory.Entry{TenantID: session.TenantID, FacilityID: in.FacilityID, ZoneID: in.ZoneID, LotID: in.SourceID, ID: id,
				Kind: "TRANSFER_OUT", Quantity: in.Amount, Reason: in.Reason, Actor: session.SubjectID, Source: "dashboard-web", IdempotencyKey: id + ":out", ReferenceID: id, OccurredAt: now}
			to := from
			to.FacilityID, to.ZoneID, to.LotID, to.ID, to.Kind, to.IdempotencyKey = in.DestinationFacilityID, in.DestinationZoneID, in.DestinationID, destEvent, "TRANSFER_IN", id+":in"
			err = svc.Transfer(ctx, s, from, to, now)
		case "export":
			out, e := svc.Export(ctx, s, in.FacilityID, in.ZoneID, in.SourceID, in.Jurisdiction, 500)
			if e != nil {
				return ActionResult{}, e
			}
			return ActionResult{CSV: out.CSV, Filename: out.Filename}, nil
		default:
			err = errors.New("unsupported inventory action")
		}
	case "advice":
		if in.Operation != "review" {
			err = errors.New("unsupported review action")
			break
		}
		svc := assistance.New(assistance.SQLStore{DB: a.DB})
		err = svc.Decide(ctx, assistance.Scope{TenantID: session.TenantID, Principal: scope, Grant: grant},
			assistance.Review{TenantID: session.TenantID, FacilityID: in.FacilityID, ZoneID: in.ZoneID,
				RecommendationID: in.SourceID, ID: id, Actor: session.SubjectID, Decision: in.State,
				Reason: in.Reason, ReviewedAt: now}, now)
	default:
		err = errors.New("unsupported or unsafe action")
	}
	if err != nil {
		return ActionResult{}, err
	}
	return ActionResult{}, nil
}
