package main

import "errors"

// Explicit operational authorization is separate from PT-15 pre-release
// evidence. EnablePotopoly still requires live schema, grants and Node probe.
const potopolyReleaseEvidence = "pt16:c04b7e17737366debafa4b6d61ea9193c98761a5:52018137729"

func authorizePotopolyMode(mode, evidence, toolchain string) error {
	switch mode {
	case "", "disabled", "restricted-acceptance":
		return nil
	case "production":
		if evidence == potopolyReleaseEvidence && toolchain == "go1.26.12" {
			return nil
		}
	}
	return errors.New("PT-16 Potopoly production authorization or patched toolchain unavailable")
}
