// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
library ResourceSessionBoundary420 {
    error OwnerAuthorizationRequired();
    function requireOwner(address principal) internal view {
        if (principal.code.length == 0) return;
        (bool ok, bytes memory data) = principal.staticcall(abi.encodeWithSignature("activeSessionSigner()"));
        if (ok && data.length == 32 && abi.decode(data,(address)) != address(0)) revert OwnerAuthorizationRequired();
    }
}
