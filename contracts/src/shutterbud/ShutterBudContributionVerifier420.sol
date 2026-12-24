// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "../rewards/OriginalWorkAdmission420.sol";
/// Verifies the independently reviewed app-owned publication commitment,
/// never a relay-provided beneficiary or arbitrary contribution type.
contract ShutterBudContributionVerifier420 {
    OriginalWorkAdmission420 public immutable admission;
    error InvalidSource();
    constructor(address admission_) {if(admission_.code.length==0)revert InvalidSource();admission=OriginalWorkAdmission420(admission_);}
    function verify(bytes32 source,address adapter) external view returns(OriginalWorkAdmission420.Review memory v){
        v=admission.review(OriginalWorkIds420.SB,source);
        if(!admission.shutterBudConfigured()||!admission.ready()||admission.paused()||v.app!=OriginalWorkIds420.SB||v.source!=source||v.publisher!=adapter||v.expiresAt<=block.timestamp||
           !OriginalWorkIds420.supported(v.app,v.kind)||v.beneficiary==address(0)||admission.revoked(admission.key(v.app,source)))revert InvalidSource();
    }
}
