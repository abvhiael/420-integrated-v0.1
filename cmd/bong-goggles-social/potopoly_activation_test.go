package main

import "testing"

func TestPT16ReleaseAuthorization(t *testing.T) {
	for _, mode := range []string{"", "disabled", "restricted-acceptance"} {
		if e := authorizePotopolyMode(mode, "", ""); e != nil {
			t.Fatal(mode, e)
		}
	}
	if e := authorizePotopolyMode("production", potopolyReleaseEvidence, "go1.26.12"); e != nil {
		t.Fatal(e)
	}
	for _, c := range [][3]string{
		{"production", "", "go1.26.12"},
		{"production", "wrong", "go1.26.12"},
		{"production", potopolyReleaseEvidence, "go1.26.11"},
		{"unrecognized", potopolyReleaseEvidence, "go1.26.12"},
	} {
		if authorizePotopolyMode(c[0], c[1], c[2]) == nil {
			t.Fatal("unauthorized activation", c)
		}
	}
}
