package security

import (
	"strings"
	"unicode"
)

// SafeCSVCell treats every exported field as untrusted, including identifiers
// and numeric text supplied by storage. Prefix risky spreadsheet cells without
// altering the underlying stored record. Keep ordinary field text unchanged.
func SafeCSVCell(value string) string {
	for _, r := range value {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return "'" + value
		}
		if unicode.IsSpace(r) {
			continue
		}
		if strings.ContainsRune("=+-@＝＋－＠", r) {
			return "'" + value
		}
		break
	}
	return value
}

// SafeCSVRow returns a separate slice so the caller's source data is unchanged.
func SafeCSVRow(row []string) []string {
	out := make([]string, len(row))
	for i, value := range row {
		out[i] = SafeCSVCell(value)
	}
	return out
}
