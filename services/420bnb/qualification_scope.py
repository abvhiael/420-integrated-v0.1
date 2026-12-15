"""Fail-closed dependency classifier for the existing BnB runtime gate.

Only reviewed communication-local paths and mechanically isolated shared-file
regions may inherit unaffected qualification. Unknown changes run the full gate.
"""
import argparse
import ast
import json
import os
from pathlib import Path
import re
import subprocess

API = "services/420bnb/api.py"
UI = "web/bnb/index.html"
PREFIX = "services/420bnb/"
TRANSPORT = {PREFIX + "communication_binding.py", PREFIX + "communication_transport.py",
             PREFIX + "messenger_chain.py", PREFIX + "messenger_service.py",
             PREFIX + "messenger_directory.py"}
DELIVERY = {PREFIX + "notification_delivery.py", PREFIX + "messenger_delivery_worker.py",
            PREFIX + "messenger_journal.py"}
TESTS = {
    PREFIX + "tests/test_bnb_r15_directory.py": "transport",
    PREFIX + "tests/r15_evm.py": "transport",
    PREFIX + "tests/test_bnb_r15_service.py": "transport",
    PREFIX + "messenger_backup.py": "delivery",
    PREFIX + "tests/test_bnb_r15_messenger_journal.py": "delivery",
    PREFIX + "tests/test_bnb_r15_delivery_worker.py": "delivery",
    PREFIX + "tests/test_bnb_r15_binding.py": "transport",
    PREFIX + "tests/test_bnb_r15_transport.py": "transport",
    PREFIX + "tests/test_bnb_r15_privacy.py": "transport",
    PREFIX + "tests/test_bnb_r15_browser_crypto.py": "client",
    PREFIX + "tests/test_bnb45_delivery.py": "delivery",
    PREFIX + "tests/test_bnb58_notifications.py": "delivery",
    PREFIX + "tests/test_bnb48_retention.py": "delivery",
}
API_START = '@app.get("/v1/bnb/booking-requests/{request_id}/messenger/authorization")'
API_END = '@app.get("/v1/bnb/booking-requests/{request_id}/messages")'
UI_START = "function economicTermsText("
UI_END = "function hostHeaders()"
API_NAMES = {"canonical_messenger_authorization", "CanonicalCommunicationInput", "canonical_messenger_operation"}


def split_region(source, start, end, after_line=False):
    if source.count(start) != 1 or source.count(end) != 1:
        raise ValueError("nonunique scope boundary")
    a = source.index(start)
    if after_line:
        a = source.index("\n", a) + 1
    b = source.index(end)
    if a >= b:
        raise ValueError("invalid scope boundary")
    return source[:a], source[a:b], source[b:]


def isolated(path, before, after):
    try:
        if path == API:
            a, old, z = split_region(before, API_START, API_END)
            b, new, y = split_region(after, API_START, API_END)
            if (a, z) != (b, y):
                return False
            for region in (old, new):
                nodes = ast.parse(region).body
                if len(nodes) != 3 or {getattr(n, "name", None) for n in nodes} != API_NAMES:
                    return False
                if not all(isinstance(n, (ast.FunctionDef, ast.ClassDef)) for n in nodes):
                    return False
            return True
        if path == UI:
            a, old, z = split_region(before, UI_START, UI_END, after_line=True)
            b, new, y = split_region(after, UI_START, UI_END, after_line=True)
            return ((a, z) == (b, y) and
                    not re.search(r"</?script\b", old + new, re.I) and
                    "function messengerHandoff(" in old and "function messengerHandoff(" in new)
        return False
    except (ValueError, SyntaxError):
        return False


def classify(changes, read):
    groups = set()
    for status, path in changes:
        if status not in ("A", "M"):
            return "full", [], "deletion or nonordinary change"
        if path.startswith(("internal/bnbnotice/", "notifications/", "mail/", "wallet/", "contracts/src/messenger/")):
            return "full", [], "shared service authority requires consumer qualification"
        if path in TRANSPORT:
            groups.add("transport")
        elif path in DELIVERY:
            groups.add("delivery")
        elif path in TESTS:
            groups.add(TESTS[path])
        elif path in (API, UI):
            if status != "M" or not isolated(path, read("base", path), read("head", path)):
                return "full", [], "shared file changed outside reviewed region"
            groups.add("transport" if path == API else "client")
        else:
            return "full", [], "unclassified dependency"
    if not groups:
        return "full", [], "empty comparison"
    return "focused", sorted(groups), "reviewed communication-local changes"


def git(*args):
    return subprocess.check_output(["git", *args])


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--base", default="")
    parser.add_argument("--head", required=True)
    parser.add_argument("--event", required=True)
    parser.add_argument("--receipt", type=Path, required=True)
    args = parser.parse_args()
    mode, groups, reason = "full", [], "explicit full qualification"
    paths = []
    merge_base = None
    if args.event == "pull_request":
        try:
            if not all(re.fullmatch(r"[0-9a-f]{40}", s) for s in (args.base, args.head)):
                raise ValueError("invalid commit")
            merge_base = git("merge-base", args.base, args.head).decode().strip()
            if merge_base != args.base:
                raise ValueError("base advancement needs full reconciliation")
            items = git("diff", "--name-status", "-z", "--no-renames", args.base, args.head).decode().split("\0")
            if items.pop() != "" or len(items) % 2:
                raise ValueError("invalid diff")
            changes = list(zip(items[::2], items[1::2]))
            paths = [p for _, p in changes]
            def read(side, path):
                sha = args.base if side == "base" else args.head
                return git("show", sha + ":" + path).decode()
            mode, groups, reason = classify(changes, read)
        except (ValueError, UnicodeError, subprocess.CalledProcessError, OSError):
            mode, groups, reason = "full", [], "comparison unavailable or not isolated"
    receipt = {"schema": "420.bnb.runtime-scope.v1", "head": args.head, "base": args.base,
               "merge_base": merge_base, "event": args.event, "mode": mode,
               "groups": groups, "changed_paths": paths, "reason": reason,
               "qualification_pass": False}
    args.receipt.parent.mkdir(parents=True, exist_ok=True)
    args.receipt.write_text(json.dumps(receipt, sort_keys=True, indent=2) + "\n")
    print(json.dumps(receipt, sort_keys=True))
    with open(os.environ["GITHUB_OUTPUT"], "a") as f:
        f.write("mode=" + mode + "\n")
        for group in ("client", "transport", "delivery"):
            f.write(group + "=" + str(mode == "full" or group in groups).lower() + "\n")


if __name__ == "__main__":
    main()
