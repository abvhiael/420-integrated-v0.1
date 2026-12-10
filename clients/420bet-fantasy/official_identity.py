"""Independent signed NHL event identity evidence; historical captures alone are not approval."""
import json
import re
from eth_account import Account
from eth_account.messages import encode_defunct
from nhl import k256

def canonical(value):
    return json.dumps(value, sort_keys=True, separators=(",", ":"), allow_nan=False).encode()

def verify_event_identity(mapping, approvals, policy, context, now):
    """Policy must come from independently authenticated governance configuration."""
    if type(now) is not int or policy["chainID"] != context["chainID"]:
        raise ValueError("invalid identity context")
    if mapping.get("mode") != "frozen-preentry" or context["lockAt"] <= 0:
        raise ValueError("pre-entry frozen mapping required")
    digest = "0x" + k256(canonical(mapping)).hex()
    if digest != context["mappingHash"] or mapping["game"] != context["game"]:
        raise ValueError("mapping differs from frozen event")
    official = mapping.get("officialNHLGameID")
    if not isinstance(official, str) or not re.fullmatch(r"[0-9]{10}", official):
        raise ValueError("official NHL game ID required")
    if not isinstance(mapping.get("officialHomeTeamID"), int) or not isinstance(mapping.get("officialAwayTeamID"), int) or mapping["officialHomeTeamID"] <= 0 or mapping["officialAwayTeamID"] <= 0 or mapping["officialHomeTeamID"] == mapping["officialAwayTeamID"]:
        raise ValueError("official team identities required")
    sources=set(); controllers=set(); upstreams=set()
    max_age=policy["maxAgeSeconds"]
    if type(max_age) is not int or not 0 < max_age <= 86400:
        raise ValueError("invalid source freshness policy")
    for item in approvals:
        source=item["source"]
        if source in sources or source not in policy["sources"]:
            raise ValueError("duplicate or unapproved source")
        approved=policy["sources"][source]
        observed=item["observedAt"]
        if type(observed) is not int or not 0 <= now-observed <= max_age or observed >= context["lockAt"]:
            raise ValueError("stale or post-entry identity approval")
        statement={"domain":"420.FANTASY.NHL.IDENTITY.V1","context":context,"mappingHash":digest,"source":source,"observedAt":observed,"evidenceHash":item["evidenceHash"]}
        if not re.fullmatch(r"0x[0-9a-f]{64}",item["evidenceHash"]) or int(item["evidenceHash"],16)==0:
            raise ValueError("missing source evidence")
        signer=Account.recover_message(encode_defunct(canonical(statement)),signature=item["signature"]).lower()
        if signer!=approved["signer"].lower() or signer in controllers or approved["upstream"] in upstreams:
            raise ValueError("invalid or non-independent approval")
        sources.add(source);controllers.add(signer);upstreams.add(approved["upstream"])
    if len(sources)<2 or "NHL" not in upstreams or "SPORTRADAR" not in upstreams:
        raise ValueError("independent official NHL and Sportradar evidence required")
    return {"mappingHash":digest,"officialNHLGameID":official,"sources":sorted(sources),"identityVerified":True,"oracleAccepted":False}
