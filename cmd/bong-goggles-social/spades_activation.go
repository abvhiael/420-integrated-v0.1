package main

import "errors"

const spadesReleaseEvidence = "sp10:5c21c7ecc8738808b5b3fe37e59bfcf100af3e8f:814c7c1c80f743038bfb60098b5812cf951613d4:e845b791937c69aca42bb1a358f186f6b01b2b29"
const spadesRulesetBlob = "e845b791937c69aca42bb1a358f186f6b01b2b29"

// Production must use the exact closed SP-9 evidence and patched binary.
// EnableSpades separately requires the canonical schema and restricted grants.
func authorizeSpadesMode(mode,evidence string,rooms,communications bool,toolchain string)error{
 switch mode{
 case "","disabled","restricted-acceptance":return nil
 case "production":
  if evidence==spadesReleaseEvidence&&rooms&&communications&&toolchain=="go1.26.12"{return nil}
 }
 return errors.New("SP-10 production authorization, patched toolchain or authenticated dependencies unavailable")
}
