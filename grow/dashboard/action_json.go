package dashboard

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strings"
	"unicode/utf8"
)

// Reject ambiguous JSON before authorization or database dispatch. The public
// contract uses exact JSON field names; nulls, aliases and duplicate decoded
// keys are not alternate representations of a private operation.
func decodeAction(body []byte) (ActionInput, error) {
	var out ActionInput
	invalid := errors.New("invalid private action JSON")
	if len(body) == 0 || len(body) > 8192 || !utf8.Valid(body) {
		return out, invalid
	}
	fields := reflect.TypeOf(out)
	allowed := make(map[string]bool, fields.NumField())
	for i := 0; i < fields.NumField(); i++ {
		allowed[strings.Split(fields.Field(i).Tag.Get("json"), ",")[0]] = true
	}
	d := json.NewDecoder(bytes.NewReader(body))
	start, err := d.Token()
	if err != nil || start != json.Delim('{') {
		return out, invalid
	}
	seen := make(map[string]bool, len(allowed))
	for d.More() {
		token, err := d.Token()
		key, ok := token.(string)
		if err != nil || !ok || !allowed[key] || seen[key] {
			return out, invalid
		}
		seen[key] = true
		var value json.RawMessage
		if d.Decode(&value) != nil || bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return out, invalid
		}
	}
	end, err := d.Token()
	if err != nil || end != json.Delim('}') || d.Decode(new(any)) != io.EOF {
		return out, invalid
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&out) != nil || out.Operation == "" {
		return ActionInput{}, invalid
	}
	return out, nil
}
