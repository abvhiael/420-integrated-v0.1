package security

import (
	"bytes"
	"encoding/csv"
	"reflect"
	"strings"
	"testing"
)

func TestR14CSVFormulaAndBoundarySafety(t *testing.T) {
	row := []string{"=1+1", "+1", "-1", "@A1", "  =1", "\ttext", "\rtext", "\ntext", "\ufeff=1", "\u200b=1", "＝1", "＋1", "－1", "＠A1", "safe,field", "quoted\"text", "ordinary", "123.45", "  ordinary", ""}
	original := append([]string(nil), row...)
	safe := SafeCSVRow(row)
	if !reflect.DeepEqual(row, original) {
		t.Fatal("source record mutated")
	}
	for i := range safe {
		if i < 14 {
			if safe[i] != "'"+row[i] {
				t.Fatalf("cell %d not neutralized", i)
			}
		} else if safe[i] != row[i] {
			t.Fatalf("ordinary cell %d changed", i)
		}
	}
	var out bytes.Buffer
	writer := csv.NewWriter(&out)
	if err := writer.Write(safe); err != nil {
		t.Fatal(err)
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		t.Fatal(err)
	}
	decoded, err := csv.NewReader(strings.NewReader(out.String())).Read()
	if err != nil || !reflect.DeepEqual(decoded, safe) {
		t.Fatalf("CSV field boundaries changed: %v", err)
	}
}
