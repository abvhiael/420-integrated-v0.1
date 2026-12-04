"""Conservative dependency selection for qualification, using complete Git diffs."""
import argparse
import json
import os
import re
import subprocess

SCOPES = {"chess", "salad-backend", "salad-web", "auth", "cribbage",
          "labyrinth-social", "labyrinth-final", "memory", "checkers-art", "checkers-web", "checkers-backend", "backgammon-art", "backgammon-web", "backgammon-backend", "backgammon-rules", "backgammon-ai", "backgammon-integration"}
WEB = "bong-goggles/web/"
SERVICE = "services/bong-goggles-account-social/"
# Only positive, narrow ownership rules may exclude a suite. Unknown inputs
# (including shared build, package, route, transport and security files) run all.
def owner(path):
    if path.startswith(("evidence/backgammon/", "docs/evidence/backgammon/")) or re.match(r"^qualification/bg-[0-9]+(?:\.[0-9]+)*/", path):
        return "backgammon-evidence"
    if path == ".github/workflows/bg-backgammon-qualification.yml" or path.startswith("scripts/qualification-policy/backgammon_"):
        return "backgammon-policy"
    if path.startswith("cmd/bong-goggles-social/") and path.split("/")[-1].startswith("backgammon_") and path.endswith("_test.go"):
        return "backgammon-integration"
    if path.startswith(WEB):
        p = path[len(WEB):]
        for game, stem in (("labyrinth", "labyrinth-cribbage"), ("cribbage", "cribbage"),
                           ("chess", "chess"), ("salad", "word-salad"), ("checkers", "checkers"), ("backgammon", "backgammon")):
            if p.startswith("assets/games/" + stem + "/"):
                return game + "-art"
        if p.startswith(("scripts/backgammon-art", "test/backgammon-art", "test/backgammon-visual", "core/backgammon-board")):
            return "backgammon-art"
        if p.startswith(("core/backgammon-rules", "test/backgammon-rules")):
            return "backgammon-rules"
        if p.startswith(("core/backgammon-ai", "test/backgammon-ai")):
            return "backgammon-ai"
        for game in ("labyrinth", "cribbage", "chess", "word-salad", "checkers", "backgammon"):
            if p == game + ".css" or p.startswith(("core/" + game + "-", "test/" + game + "-", "scripts/" + game + "-")):
                return game.replace("word-salad", "salad") + "-web"
    if path.startswith(SERVICE):
        p = path[len(SERVICE):]
        if re.match(r"bg7[0-9a-z_]*_integration_test\.go$", p):
            return "backgammon-integration"
        if p.startswith("classic_backgammon_rules"):
            return "backgammon-rules"
        if p.startswith(("classic_backgammon_ai", "classic_backgammon_bots")):
            return "backgammon-ai"
        for game in ("labyrinth", "cribbage", "chess", "word_salad", "checkers", "backgammon"):
            if p.startswith("classic_" + game + "_") or p == "classic_" + game + ".go":
                return game.replace("word_salad", "salad") + "-backend"
    return "shared-or-unknown"

DEPENDENTS = {
    "backgammon-evidence": set(),
    "backgammon-policy": {"backgammon-art", "backgammon-rules", "backgammon-ai", "backgammon-web", "backgammon-backend", "backgammon-integration"},
    "backgammon-integration": {"backgammon-integration"},
    "backgammon-rules": {"backgammon-rules", "backgammon-ai", "backgammon-backend", "backgammon-web", "backgammon-integration"},
    "backgammon-ai": {"backgammon-ai", "backgammon-backend", "backgammon-integration"},
    "backgammon-art": {"backgammon-art", "backgammon-integration"}, "backgammon-web": {"backgammon-web", "backgammon-integration"},
    "backgammon-backend": {"backgammon-backend", "backgammon-web", "memory", "backgammon-integration"},
    "labyrinth-art": set(), "labyrinth-web": {"labyrinth-social", "labyrinth-final"},
    "labyrinth-backend": {"labyrinth-social", "labyrinth-final", "memory"},
    "cribbage-art": {"cribbage"}, "cribbage-web": {"cribbage", "labyrinth-social", "labyrinth-final"},
    "cribbage-backend": {"cribbage", "labyrinth-social", "labyrinth-final", "memory"},
    "chess-art": {"chess"}, "chess-web": {"chess"}, "chess-backend": {"chess", "memory"},
    "salad-art": {"salad-web"}, "salad-web": {"salad-web"},
    "salad-backend": {"salad-backend", "salad-web", "memory"},
    "checkers-art": {"checkers-art", "checkers-web"}, "checkers-web": {"checkers-web", "checkers-art"}, "checkers-backend": {"checkers-backend", "checkers-web", "memory"},
}
# Only pure decoration is exempted from unrelated security suites. Any code
# that touches identity, auth, privacy, security, sessions, routes or shared
# boundaries is conservatively escalated even when its filename has an owner.
SENSITIVE = re.compile(r"auth|identity|security|privac|session|route|room|replay|wallet|signer|secret|credential|permission|activation|transport", re.I)

def classify(paths):
    owners = set()
    for path in paths:
        group = owner(path)
        if group == "backgammon-evidence":
            owners.add(group)
            continue
        if group == "shared-or-unknown" or (group != "backgammon-integration" and not group.endswith("-art") and SENSITIVE.search(path.split("/")[-1])):
            return set(SCOPES), "shared/security/unknown: " + path
        owners.add(group)
    if not owners:
        return set(SCOPES), "empty or unavailable change set"
    return set().union(*(DEPENDENTS[x] for x in owners)), ", ".join(sorted(owners))

def changed(base, head):
    # No rename detection: both old and new paths are included. NUL-delimited
    # names preserve spaces and prevent a crafted path from hiding a change.
    raw = subprocess.check_output(["git", "diff", "--no-renames", "--name-only", "-z", base, head])
    return [os.fsdecode(p) for p in raw.split(b"\0") if p]

def main():
    p = argparse.ArgumentParser()
    p.add_argument("--scope", required=True, choices=sorted(SCOPES))
    p.add_argument("--event", required=True)
    p.add_argument("--base", default="")
    p.add_argument("--head", required=True)
    args = p.parse_args()
    required, reason = set(SCOPES), "manual/release or unavailable comparison"
    if args.event in ("pull_request", "push") and all(re.fullmatch(r"[0-9a-f]{40}", x) and x != "0"*40 for x in (args.base,args.head)):
        try:
            base = subprocess.check_output(["git","merge-base",args.base,args.head], text=True).strip() if args.event == "pull_request" else args.base
            required, reason = classify(changed(base,args.head))
        except (OSError, subprocess.CalledProcessError):
            pass
    decision = args.scope in required
    print(json.dumps({"scope": args.scope, "required": decision, "reason": reason, "selected": sorted(required)}))
    with open(os.environ["GITHUB_OUTPUT"], "a", encoding="utf-8") as out:
        out.write("required=" + str(decision).lower() + "\n")

if __name__ == "__main__":
    main()
