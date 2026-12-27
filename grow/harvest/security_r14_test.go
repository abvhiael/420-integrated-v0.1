package harvest

import (
	"context"
	"encoding/csv"
	"strings"
	"testing"
	"time"

	"github.com/420integrated/420-integrated/grow/security"
)

func TestR14HarvestExportAllFields(t *testing.T) {
	now := time.Now().UTC()
	db := &fakeStore{rows: []Record{{TenantID: "t", FacilityID: "f", ZoneID: "z", PlantID: "＝PLANT", ID: "=HARVEST", CultivarID: "\ufeff=CULTIVAR", WeightGrams: 12, HarvestedAt: now.Add(-time.Hour), Actor: "@ACTOR", Source: "\t=SOURCE"}}}
	s := New(db)
	report, err := s.ExportProduction(context.Background(), owner("t", security.Reviewer), "f", "z", now.Add(-24*time.Hour), now, 10)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(string(report.CSV))).ReadAll()
	if err != nil || len(rows) != 2 {
		t.Fatal("invalid CSV", err)
	}
	if rows[1][1] != "'=HARVEST" || rows[1][2] != "'＝PLANT" || rows[1][7] != "'\t=SOURCE" || rows[1][8] != "'@ACTOR" || rows[1][9] != "'\ufeff=CULTIVAR" {
		t.Fatal("untrusted export field was not neutralized")
	}
	if _, err := s.ExportProduction(context.Background(), owner("t", security.Technician), "f", "z", now.Add(-24*time.Hour), now, 10); err != ErrDenied {
		t.Fatal("unauthorized export", err)
	}
}
