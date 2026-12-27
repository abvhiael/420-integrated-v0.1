package httpapi

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"github.com/420integrated/420-integrated/location/uikit"
)

func (s Server) placePage(w http.ResponseWriter, r *http.Request) {
	if s.Places == nil {
		reject(w, http.StatusServiceUnavailable, "place source unavailable")
		return
	}
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		reject(w, http.StatusBadRequest, "invalid places parameters")
		return
	}
	for key, all := range values {
		if len(all) != 1 || (key != "category" && key != "query" && key != "limit" && key != "offset" && key != "revision") {
			reject(w, http.StatusBadRequest, "unsupported places parameters")
			return
		}
	}
	q := uikit.PlaceQuery{Category: values.Get("category"), Query: values.Get("query"), Revision: values.Get("revision"), Limit: 50}
	if values.Has("limit") {
		q.Limit, err = strconv.Atoi(values.Get("limit"))
		if err != nil {
			reject(w, http.StatusBadRequest, "invalid page limit")
			return
		}
	}
	if values.Has("offset") {
		q.Offset, err = strconv.Atoi(values.Get("offset"))
		if err != nil {
			reject(w, http.StatusBadRequest, "invalid page offset")
			return
		}
	}
	if q.Validate() != nil {
		reject(w, http.StatusBadRequest, "invalid places parameters")
		return
	}
	page, err := uikit.BuildPlacePage(s.Places.ListAll(), q)
	if errors.Is(err, uikit.ErrPageChanged) {
		reject(w, http.StatusConflict, "public places changed; restart")
		return
	}
	if err != nil {
		reject(w, http.StatusServiceUnavailable, "place projection unavailable")
		return
	}
	reply(w, http.StatusOK, envelope[uikit.PlacePage]{Version: Version, Data: page})
}
