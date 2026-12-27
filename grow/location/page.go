package grow

import (
	"context"
	"errors"

	"github.com/420integrated/420-integrated/genesis/svc2/sdk"
	"github.com/420integrated/420-integrated/location/uikit"
)

type PageReader interface {
	PlacesPage(context.Context, uikit.PlaceQuery) (uikit.PlacePage, error)
}

type Page struct {
	Items      []Card
	Empty      bool
	Total      int
	NextOffset *int
	Revision   string
}

// ReadPage never expands the canonical source's precision or treats a Registry
// reference as a verification assertion. Invalid pages are rejected whole.
func ReadPage(ctx context.Context, reader PageReader, q uikit.PlaceQuery) (Page, error) {
	if reader == nil {
		return Page{}, ErrUnavailable
	}
	if q.Category != "FARM,BUSINESS" && q.Category != "FARM" && q.Category != "BUSINESS" {
		return Page{}, ErrInvalidProjection
	}
	p, err := reader.PlacesPage(ctx, q)
	if errors.Is(err, uikit.ErrPageChanged) {
		return Page{}, uikit.ErrPageChanged
	}
	if err != nil {
		return Page{}, ErrUnavailable
	}
	if uikit.ValidatePlacePage(p, q) != nil {
		return Page{}, ErrInvalidProjection
	}
	v, err := Read(ctx, pageItems{uikit.View{Items: p.Items, Empty: p.Empty}})
	if err != nil || len(v.Items) != len(p.Items) {
		return Page{}, ErrInvalidProjection
	}
	return Page{Items: v.Items, Empty: p.Empty, Total: p.Total, NextOffset: p.NextOffset, Revision: p.Revision}, nil
}

type pageItems struct{ view uikit.View }

func (p pageItems) Places(context.Context) (uikit.View, error) { return p.view, nil }

var _ PageReader = sdk.Client{}
