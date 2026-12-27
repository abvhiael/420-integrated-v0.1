package inventory

import (
	"context"
	"encoding/csv"
	"strings"
	"testing"
	"time"

	"github.com/420integrated/420-integrated/grow/security"
)

func TestR14InventoryExportAllFields(t *testing.T) {
	now := time.Now().UTC()
	db := &fakeStore{
		lot:     Lot{TenantID: "t", FacilityID: "f", ZoneID: "z", ID: "=LOT", Kind: "INPUT", Unit: "g", HarvestID: "\ufeff=HARVEST", CreatedBy: "@ACTOR"},
		balance: 10,
		entries: []Entry{{TenantID: "t", FacilityID: "f", ZoneID: "z", LotID: "=LOT", ID: "＋EVENT", Kind: "RECEIVE", Quantity: 10, Reason: "\t=REASON", Actor: "u", Source: "manual", OccurredAt: now}},
	}
	s := New(db)
	report, err := s.Export(context.Background(), owner("t", security.Reviewer), "f", "z", "=LOT", "GENERIC", 10)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(string(report.CSV))).ReadAll()
	if err != nil || len(rows) != 3 {
		t.Fatal("invalid CSV", err)
	}
	if rows[1][2] != "'=LOT" || rows[1][14] != "'\ufeff=HARVEST" || rows[1][18] != "'@ACTOR" || rows[2][6] != "'＋EVENT" || rows[2][9] != "'\t=REASON" {
		t.Fatal("untrusted export field was not neutralized")
	}
	if _, err := s.Export(context.Background(), owner("t", security.Technician), "f", "z", "=LOT", "GENERIC", 10); err != ErrDenied {
		t.Fatal("unauthorized export", err)
	}
}
