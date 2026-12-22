package matcher

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestRM15PureConstructorReplayBoundaries(t *testing.T) {
	// Copy exact compiled bytes to memory and return; appended argument data is
	// addressable by CODECOPY but is never executable or a valid jump destination.
	for _, tc := range []struct {
		code    string
		program int
		want    []byte
		ok      bool
	}{
		{"6002600c5f3960025ff3aabbccdd", 10, []byte{0xcc, 0xdd}, true},
		{"600160005260206000f3", 10, append(make([]byte, 31), 1), true},
		{"5f5f19125f5260205ff3", 10, append(make([]byte, 31), 1), true}, // -1 < 0
		{"5f195f135f5260205ff3", 10, append(make([]byte, 31), 1), true}, // 0 > -1
		{"6003565b600156", 7, nil, false},                               // invalid jump
		{"5b5f56", 3, nil, false},                                       // loop budget
		{"335f5260205ff3", 7, nil, false},                               // CALLER not allowed
		{"60015f5560015ff3", 8, nil, false},                             // SSTORE not allowed
		{"620fffff5160015ff3", 9, nil, false},                           // oversized memory
	} {
		code, e := hex.DecodeString(tc.code)
		if e != nil {
			t.Fatal(e)
		}
		got, ok := pureCreation(code, tc.program)
		if ok != tc.ok || !bytes.Equal(got, tc.want) {
			t.Fatalf("%s: got %x %v want %x %v", tc.code, got, ok, tc.want, tc.ok)
		}
	}
}
