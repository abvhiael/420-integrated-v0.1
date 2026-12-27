package dashboard

import (
	"errors"
	"net/url"
	"strings"
	"testing"
)

func TestR09PageQueryAndCursorBinding(t *testing.T) {
	session := Session{TenantID: "tenant-a", SubjectID: "operator", Role: "OWNER"}
	q := url.Values{"pageSize": {"50"}, "search": {"commercial"}}
	p, err := parsePageQuery(q.Encode(), session, "plants")
	if err != nil || p.size != 50 || p.search != "commercial" {
		t.Fatal(p, err)
	}
	token := p.cursor("", "plant")
	q.Set("after", token)
	if page, err := parsePageQuery(q.Encode(), session, "plants"); err != nil || page.afterID != "plant" {
		t.Fatal(page, err)
	}
	for _, section := range []string{"inventory", "harvests"} {
		if _, err := parsePageQuery(q.Encode(), session, section); !errors.Is(err, ErrPageQuery) {
			t.Fatal("cross-section cursor accepted", section, err)
		}
	}
	session.SubjectID = "other"
	if _, err := parsePageQuery(q.Encode(), session, "plants"); !errors.Is(err, ErrPageQuery) {
		t.Fatal("cross-subject cursor accepted", err)
	}
	session.SubjectID = "operator"
	q.Set("search", "different")
	if _, err := parsePageQuery(q.Encode(), session, "plants"); !errors.Is(err, ErrPageQuery) {
		t.Fatal("cross-filter cursor accepted", err)
	}
	for _, raw := range []string{
		"pageSize=0", "pageSize=101", "pageSize=50&pageSize=51", "pageSize=50&after=garbage", "pageSize=50&wallet=anything",
		"pageSize=50&zoneId=aaaaaaaa-4444-4444-8444-444444444444", "pageSize=50&plantId=not-a-uuid",
		"pageSize=50&search=" + strings.Repeat("x", 121), "pageSize=50&kind=analytics",
	} {
		if _, err := parsePageQuery(raw, session, "plants"); !errors.Is(err, ErrPageQuery) {
			t.Fatalf("invalid query accepted %s: %v", raw, err)
		}
	}
}

func TestR09AllApprovedSectionProjectionsAreFixedAndBounded(t *testing.T) {
	for section := range known {
		query, _, err := pageProjection(section, "tenant", "operator", "", "", pageQuery{mode: "list"})
		if err != nil || !strings.Contains(query, "tenant_id=$1::uuid") || !strings.Contains(query, "stamp") || strings.Contains(query, " LIMIT 100") || strings.Contains(query, " LIMIT 501") {
			t.Fatalf("section %s missing paging projection: %s %v", section, query, err)
		}
	}
}
