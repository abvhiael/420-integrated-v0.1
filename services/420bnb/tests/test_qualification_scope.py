"""Qualification scope regression: unclassified changes never select a reduced gate."""
import importlib.util
from pathlib import Path
import pytest

path = Path(__file__).resolve().parents[1] / "qualification_scope.py"
spec = importlib.util.spec_from_file_location("bnb_qualification_scope", path)
scope = importlib.util.module_from_spec(spec)
spec.loader.exec_module(scope)


def no_read(*args):
    raise AssertionError("unexpected shared-file lookup")


@pytest.mark.parametrize("path,group", [
    ("services/420bnb/communication_transport.py", "transport"),
    ("services/420bnb/messenger_directory.py", "transport"),
    ("services/420bnb/tests/test_bnb_r15_directory.py", "transport"),
    ("services/420bnb/tests/r15_evm.py", "transport"),
    ("services/420bnb/communication_binding.py", "transport"),
    ("services/420bnb/notification_delivery.py", "delivery"),
    ("services/420bnb/tests/test_bnb_r15_browser_crypto.py", "client"),
])
def test_reviewed_paths(path, group):
    assert scope.classify([("M", path)], no_read)[:2] == ("focused", [group])


@pytest.mark.parametrize("path", [
    ".github/workflows/bnb-runtime.yml",
    "services/420bnb/qualification_scope.py",
    "services/420bnb/migrations/033.sql",
    "services/420bnb/production.py",
    "services/420bnb/Dockerfile",
    "services/420bnb/worker.py",
    "services/420bnb/tests/test_unknown.py",
    "mail/http.go",
])
def test_unknown_paths_force_full(path):
    assert scope.classify([("M", "services/420bnb/communication_transport.py"), ("M", path)], no_read)[0] == "full"


def test_deletion_and_empty_force_full():
    assert scope.classify([], no_read)[0] == "full"
    assert scope.classify([("D", "services/420bnb/communication_transport.py")], no_read)[0] == "full"


def test_combined_groups():
    assert scope.classify([("M", "services/420bnb/communication_binding.py"),
                           ("M", "services/420bnb/notification_delivery.py")], no_read)[:2] == ("focused", ["delivery", "transport"])


def test_real_shared_api_boundary():
    original = (path.parent / "api.py").read_text()
    changed = original.replace('"delivery_confirmed":False}', '"delivery_confirmed":False,"fixture":True}', 1)
    assert changed != original and scope.isolated(scope.API, original, changed)
    assert not scope.isolated(scope.API, original, "# outside region\n" + changed)
    assert not scope.isolated(scope.API, original, changed.replace(scope.API_END, "extra = 1\n" + scope.API_END))


def test_real_shared_ui_boundary():
    original = (path.parents[2] / "web/bnb/index.html").read_text()
    changed = original.replace("Open encrypted Messenger conversation", "Open secure conversation", 1)
    assert changed != original and scope.isolated(scope.UI, original, changed)
    assert not scope.isolated(scope.UI, original, "<!-- outside -->" + changed)
    assert not scope.isolated(scope.UI, original, changed.replace(scope.UI_END, "</script>\n<script>\n" + scope.UI_END))
