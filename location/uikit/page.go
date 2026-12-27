package uikit

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/420integrated/420-integrated/location/model"
)

const MaxPublicDirectoryItems = 10000
const MaxPublicPageSize = 100

var ErrPageChanged = errors.New("public place revision changed")
var ErrPageInvalid = errors.New("invalid public place page")

type PlaceQuery struct {
	Category string
	Query    string
	Limit    int
	Offset   int
	Revision string
}

type PlacePage struct {
	Items      []Item `json:"items"`
	Empty      bool   `json:"empty"`
	Total      int    `json:"total"`
	NextOffset *int   `json:"nextOffset,omitempty"`
	Revision   string `json:"revision"`
}

func ValidRevision(s string) bool {
	if len(s) != 64 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil && s == strings.ToLower(s)
}

func (q PlaceQuery) Validate() error {
	if q.Limit < 1 || q.Limit > MaxPublicPageSize || q.Offset < 0 || q.Offset > MaxPublicDirectoryItems ||
		q.Offset > 0 && !ValidRevision(q.Revision) || q.Revision != "" && !ValidRevision(q.Revision) ||
		len(q.Query) > 120 || !validText(q.Query, 120, false) {
		return ErrPageInvalid
	}
	if q.Category != "" && q.Category != "ALL" && q.Category != "FARM,BUSINESS" && !model.ValidCategory(model.Category(q.Category)) {
		return ErrPageInvalid
	}
	return nil
}

func validText(s string, max int, required bool) bool {
	return len(s) <= max && utf8.ValidString(s) && (!required || strings.TrimSpace(s) != "") &&
		strings.IndexFunc(s, unicode.IsControl) < 0
}

// ValidatePublicItem is a strict presentation contract, not an attestation
// of the publisher's identity, ownership, or Registry verification.
func ValidatePublicItem(p Item) error {
	if !validText(p.ID, 256, true) || !validText(p.Name, 512, true) ||
		!validText(p.Source, 512, true) || !validText(p.RegistryRecordID, 256, false) ||
		!validText(p.City, 256, false) || !validText(p.Region, 256, false) || !validText(p.Country, 256, false) ||
		!model.ValidCategory(p.Category) {
		return ErrPageInvalid
	}
	switch p.Kind {
	case KindArea:
		if p.Latitude != nil || p.Longitude != nil || strings.TrimSpace(p.City+p.Region+p.Country) == "" {
			return ErrPageInvalid
		}
	case KindPin:
		if p.Latitude == nil || p.Longitude == nil || !(*p.Latitude >= -90 && *p.Latitude <= 90 && *p.Longitude >= -180 && *p.Longitude <= 180) {
			return ErrPageInvalid
		}
	default:
		return ErrPageInvalid
	}
	return nil
}

func matches(p Item, q PlaceQuery) bool {
	if q.Category == "FARM,BUSINESS" {
		if p.Category != model.CategoryFarm && p.Category != model.CategoryBusiness {
			return false
		}
	} else if q.Category != "" && q.Category != "ALL" && string(p.Category) != q.Category {
		return false
	}
	needle := strings.ToLower(strings.TrimSpace(q.Query))
	return strings.Contains(strings.ToLower(p.Name+" "+p.City+" "+p.Region+" "+p.Country), needle)
}

// BuildPlacePage revalidates the complete current public projection before
// selecting a page. Only projected public fields contribute to its revision;
// private records, coordinates and counts never participate.
func BuildPlacePage(places []model.Place, q PlaceQuery) (PlacePage, error) {
	if err := q.Validate(); err != nil {
		return PlacePage{}, err
	}
	items := make([]Item, 0)
	seen := map[string]bool{}
	count := 0
	for _, p := range places {
		if p.Visibility != model.VisibilityPublic {
			continue
		}
		count++
		if count > MaxPublicDirectoryItems || seen[p.ID] {
			return PlacePage{}, ErrPageInvalid
		}
		seen[p.ID] = true
		v, err := Build([]model.Place{p})
		if err != nil {
			return PlacePage{}, ErrPageInvalid
		}
		if len(v.Items) == 0 {
			continue // Existing coarse-geography suppression.
		}
		item := v.Items[0]
		if err := ValidatePublicItem(item); err != nil {
			return PlacePage{}, err
		}
		if matches(item, q) {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	raw, err := json.Marshal(struct {
		Category string
		Query    string
		Items    []Item
	}{q.Category, strings.TrimSpace(q.Query), items})
	if err != nil {
		return PlacePage{}, ErrPageInvalid
	}
	sum := sha256.Sum256(raw)
	revision := hex.EncodeToString(sum[:])
	if q.Revision != "" && q.Revision != revision {
		return PlacePage{}, ErrPageChanged
	}
	result := PlacePage{Items: []Item{}, Empty: true, Total: len(items), Revision: revision}
	if q.Offset > len(items) {
		return PlacePage{}, ErrPageInvalid
	}
	end := min(q.Offset+q.Limit, len(items))
	result.Items = append(result.Items, items[q.Offset:end]...)
	result.Empty = len(result.Items) == 0
	if end < len(items) {
		result.NextOffset = &end
	}
	return result, nil
}

func ValidatePlacePage(p PlacePage, q PlaceQuery) error {
	if q.Validate() != nil || p.Items == nil || !ValidRevision(p.Revision) || q.Revision != "" && p.Revision != q.Revision ||
		p.Total < 0 || p.Total > MaxPublicDirectoryItems || q.Offset > p.Total ||
		len(p.Items) != min(q.Limit, p.Total-q.Offset) || p.Empty != (len(p.Items) == 0) {
		return ErrPageInvalid
	}
	end := q.Offset + len(p.Items)
	if end < p.Total {
		if p.NextOffset == nil || *p.NextOffset != end {
			return ErrPageInvalid
		}
	} else if p.NextOffset != nil {
		return ErrPageInvalid
	}
	last := ""
	for _, item := range p.Items {
		if ValidatePublicItem(item) != nil || !matches(item, q) || item.ID <= last {
			return ErrPageInvalid
		}
		last = item.ID
	}
	return nil
}
