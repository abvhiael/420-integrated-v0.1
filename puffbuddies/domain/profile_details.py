"""Closed PB-0.14 private compatibility vocabulary; no identity or location fields."""
from puffbuddies.domain.types import CannabisUse

FIELD_MAP={"displayName":"display_name","about":"bio","prompt":"prompt_1","prompt2":"prompt_2","prompt3":"prompt_3",
           "pronouns":"pronouns","relationshipIntent":"relationship_intent","lifestyle":"lifestyle","interests":"interests"}
USES={"NON_USER":CannabisUse.NONE,"OCCASIONAL_USER":CannabisUse.OCCASIONAL,"REGULAR_USER":CannabisUse.REGULAR,
      "FREQUENT_USER":CannabisUse.FREQUENT,"PREFER_NOT_TO_SAY":CannabisUse.PREFER_NOT_TO_SAY}
VOCAB={
 "methods":("SMOKE","VAPE","EDIBLE","BEVERAGE","CONCENTRATE","TOPICAL","CAPSULE_OR_OIL","OTHER","NONE","PREFER_NOT_TO_SAY"),
 "contexts":("SOLO","SOCIAL","PARTNER_ONLY","EVENTS","HOME_ONLY","OUTDOORS","FLEXIBLE","PREFER_NOT_TO_SAY"),
 "boundaries":("SMOKE_FREE_HOME","NO_INDOOR_SMOKING","OUTDOOR_ONLY","NO_USE_AROUND_CHILDREN","NO_USE_AROUND_PETS","NO_USE_BEFORE_DRIVING","SCENT_SENSITIVE","FLEXIBLE","CUSTOM_PRIVATE_BOUNDARY"),
 "partner_compatibility":("OK_WITH_NON_USER","OK_WITH_OCCASIONAL_USE","OK_WITH_REGULAR_USE","OK_WITH_FREQUENT_USE","PREFER_SIMILAR_USE","PREFER_NO_USE","NO_PREFERENCE")}
def parse_cannabis(value):
    if not isinstance(value,dict) or set(value)!={"use_status",*VOCAB} or value["use_status"] not in USES:raise ValueError("invalid cannabis profile")
    out={"use_status":value["use_status"]}
    for k,allowed in VOCAB.items():
        v=value[k]
        if not isinstance(v,list) or any(not isinstance(x,str) or x not in allowed for x in v) or len(set(v))!=len(v):raise ValueError("invalid cannabis vocabulary")
        if len(v)>1 and set(v)&{"NONE","PREFER_NOT_TO_SAY","NO_PREFERENCE","PREFER_SIMILAR_USE","PREFER_NO_USE","FLEXIBLE"}:raise ValueError("ambiguous compatibility selection")
        out[k]=sorted(v)
    return out
def cannabis_self(row):
    if row is None:return {"use_status":"PREFER_NOT_TO_SAY",**{k:[] for k in VOCAB}}
    return parse_cannabis({k:row[k] for k in ("use_status",*VOCAB)})
def use_for(details):return USES[details["use_status"]]
def allowed_for(details):
    choices=details["partner_compatibility"]
    if not choices or choices==["NO_PREFERENCE"]:return None
    if choices==["PREFER_SIMILAR_USE"]:return frozenset({use_for(details)})
    if choices==["PREFER_NO_USE"]:return frozenset({CannabisUse.NONE})
    mapping=dict(zip(VOCAB["partner_compatibility"][:4],list(USES.values())[:4]))
    return frozenset(mapping[x] for x in choices)
