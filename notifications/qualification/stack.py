#!/usr/bin/env python3
"""Local Anvil + real Indexer and Notifications binaries, with a synthetic Engine edge."""
import contextlib
import hashlib
import http.server
import json
import os
from pathlib import Path
import socket
import subprocess
import sys
import threading
import time
import urllib.error
import urllib.request

ROOT = Path(__file__).resolve().parents[2]
ADDRESS = "0x0000000000000000000000000000000000000434"
FIRST = "a" * 48
SECOND = "b" * 48


def free_port():
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        return sock.getsockname()[1]


def json_request(url, data=None, token=None, method=None):
    headers = {"Content-Type": "application/json"}
    if token is not None:
        headers["Authorization"] = "Bearer " + token
    request = urllib.request.Request(url, data=None if data is None else json.dumps(data).encode(),
                                     headers=headers, method=method)
    try:
        with urllib.request.urlopen(request, timeout=2) as result:
            return result.status, json.load(result)
    except urllib.error.HTTPError as exc:
        return exc.code, exc.read()


def wait(predicate, label, seconds=25):
    until = time.monotonic() + seconds
    while time.monotonic() < until:
        try:
            result = predicate()
            if result:
                return result
        except (OSError, ValueError):
            pass
        time.sleep(.15)
    raise AssertionError("timed out waiting for " + label)


def stop(process):
    if process.poll() is None:
        process.terminate()
        try:
            process.wait(timeout=8)
        except subprocess.TimeoutExpired:
            process.kill()
            process.wait(timeout=5)


def run(indexer, notifications, work):
    work.mkdir(mode=0o700)
    ports = [free_port() for _ in range(3)]
    rpcurl, indexurl, notifyurl = [f"http://127.0.0.1:{port}" for port in ports]

    def rpc(method, args=()):
        status, body = json_request(rpcurl, {"jsonrpc": "2.0", "id": 1, "method": method, "params": list(args)})
        if status != 200 or "result" not in body:
            raise AssertionError((method, body))
        return body["result"]

    class EngineFixture(http.server.BaseHTTPRequestHandler):
        def log_message(self, *_):
            pass

        def do_POST(self):
            if not self.headers.get("Authorization", "").startswith("Bearer "):
                self.send_error(401)
                return
            body = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
            if body["method"] == "engine420_getSystemCallLogsV1":
                block = rpc("eth_getBlockByHash", [body["params"][0], False])
                result = {"blockHash": block["hash"], "blockNumber": block["number"],
                          "batchRoot": block["extraData"], "logs": []}
                response = {"jsonrpc": "2.0", "id": body["id"], "result": result}
            else:
                _, response = json_request(rpcurl, body)
            wire = json.dumps(response).encode()
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(wire)))
            self.end_headers()
            self.wfile.write(wire)

    def cast(*args):
        return subprocess.check_output(["cast", *args, "--rpc-url", rpcurl], text=True, timeout=15).strip()

    with contextlib.ExitStack() as stack:
        def process(argv, name, env=None):
            log = stack.enter_context((work / (name + ".log")).open("wb"))
            child = subprocess.Popen(argv, cwd=ROOT, env=env, stdout=log, stderr=log)
            stack.callback(stop, child)
            return child

        process(["anvil", "--host", "127.0.0.1", "--port", str(ports[0]), "--chain-id", "420",
                 "--slots-in-an-epoch", "1"], "anvil")
        wait(lambda: rpc("eth_chainId") == "0x1a4", "Anvil")
        artifact = json.loads((ROOT / "contracts/artifacts/ProtocolRegistry.json").read_text())
        rpc("anvil_setCode", [ADDRESS, artifact["deployedBytecode"]])
        governance = artifact["constructor"]["arguments"]["timelock_"]
        rpc("anvil_setBalance", [governance, "0x1000000000000000000"])
        rpc("anvil_impersonateAccount", [governance])
        rpc("anvil_mine", ["0x5"])
        service = subprocess.check_output(["cast", "keccak", "420/service/notifications/v1"], text=True).strip()
        genesis = rpc("eth_getBlockByNumber", ["0x0", False])["hash"]
        pinned = rpc("eth_getBlockByNumber", ["finalized", False])
        pin = {"chainId": 420, "genesisHash": genesis, "registryAddress": ADDRESS,
               "registryRuntimeHash": artifact["runtimeCodeHash"], "finalityMode": "rpc-finalized",
               "finalizedBlock": int(pinned["number"], 16), "finalizedHash": pinned["hash"]}
        (work / "release.json").write_text(json.dumps(pin))
        credentials = work / "credentials.json"
        credentials.write_text(json.dumps({"alice": hashlib.sha256(FIRST.encode()).hexdigest(),
                                           "bob": hashlib.sha256(SECOND.encode()).hexdigest()}))
        credentials.chmod(0o600)
        (work / "jwt").write_text("aa" * 32)
        (work / "jwt").chmod(0o600)
        target = "https://notifications.example.org/"
        releases = [{"serviceId": service, "version": 1, "origin": "https://notifications.example.org", "url": target}]
        (work / "launch.json").write_text(json.dumps({"schema": "420-appstore-launch-v1", "chainId": 420,
                                                      "releases": releases}))
        fixture = stack.enter_context(http.server.ThreadingHTTPServer(("127.0.0.1", 0), EngineFixture))
        threading.Thread(target=fixture.serve_forever, daemon=True).start()
        stack.callback(fixture.shutdown)

        def consensus_status():
            height = int(rpc("eth_blockNumber"), 16)
            records = []
            for number in range(1, height + 1):
                block = rpc("eth_getBlockByNumber", [hex(number), False])
                records.append({"slot": number, "execution_block_hash": block["hash"],
                                "consensus_block_root": block["hash"], "producer_seat": 1, "certified": True})
            status = {"next_slot": height + 1, "active_seats": [1, 2, 3],
                      "scheduled_proposer": {"slot": height + 1, "primary": 1, "fallback1": 2, "fallback2": 3},
                      "produced_blocks": records}
            tmp = work / "status.tmp"
            tmp.write_text(json.dumps(status))
            tmp.replace(work / "consensus.json")
            return height

        indexenv = dict(os.environ, INDEXER_RPC_URL=rpcurl, INDEXER_HTTP_ADDR=f"127.0.0.1:{ports[1]}",
                        INDEXER_ENGINE_URL=f"http://127.0.0.1:{fixture.server_port}",
                        INDEXER_JWT_SECRET=str(work / "jwt"), INDEXER_CONSENSUS_STATUS_PATH=str(work / "consensus.json"),
                        INDEXER_STORE_PATH=str(work / "indexer.json"), INDEXER_EXPECTED_GENESIS_HASH=genesis,
                        INDEXER_REGISTRY_RUNTIME_HASH=pin["registryRuntimeHash"], INDEXER_POLL_INTERVAL="1s",
                        INDEXER_MAX_HEAD_AGE="10m")
        notifyenv = dict(os.environ, NOTIFICATIONS_CHAIN_ID="420", NOTIFICATIONS_INDEXER_URL=indexurl,
                         NOTIFICATIONS_RPC_URL=rpcurl, NOTIFICATIONS_LISTEN_ADDR=f"127.0.0.1:{ports[2]}",
                         NOTIFICATIONS_RELEASE_BINDING=str(work / "release.json"), NOTIFICATIONS_REQUEST_TIMEOUT="3s",
                         NOTIFICATIONS_INBOX_STORE=str(work / "inbox.json"), NOTIFICATIONS_OWNER_CREDENTIALS=str(credentials),
                         NOTIFICATIONS_WALLET_LAUNCH_POLICY=str(work / "launch.json"), NOTIFICATIONS_POLL_INTERVAL="250ms",
                         NOTIFICATIONS_WALLET_RECEIVER_URL="https://wallet.example.org/appstore-launch.html")

        def feed(token=FIRST):
            status, page = json_request(notifyurl + "/v1/notifications", token=token)
            assert status == 200, page
            return page["items"]

        def preferences(enabled):
            return json_request(notifyurl + "/v1/notification-preferences", {"enabled": enabled}, FIRST, "PUT")[0]

        def indexed(height):
            status, health = json_request(indexurl + "/v1/health")
            assert status == 200
            return health["health"]["indexedHeight"] >= height

        def publish(ver, metadata):
            h = "0x" + metadata * 64
            cast("send", "--unlocked", "--from", governance, ADDRESS,
                 "publishRegisteredService(bytes32,address,bytes32,uint32,bool,uint8,bytes32,bytes32,bytes32)",
                 service, ADDRESS, h, str(ver), "true", "2", h, h, h)

        consensus_status()
        indexer_process = process([indexer], "indexer", indexenv)
        notifications_process = process([notifications], "notifications", notifyenv)
        wait(lambda: json_request(notifyurl + "/readyz")[0] == 200, "real Indexer and Notifications readiness")
        assert json_request(notifyurl + "/v1/notifications")[0] == 401
        assert preferences(True) == 200

        branch = rpc("evm_snapshot")
        publish(1, "a")
        height = consensus_status()
        wait(lambda: indexed(height), "unfinalized publication ingestion")
        assert feed() == []
        assert rpc("evm_revert", [branch]) is True
        publish(1, "b")
        rpc("anvil_mine", ["0x5"])
        consensus_status()
        event = wait(lambda: feed() or None, "one finalized replacement publication")[0]
        assert len(feed()) == 1 and not feed(SECOND)
        assert event["provenance"]["blockHash"] == rpc("eth_getBlockByNumber",
            [hex(event["provenance"]["blockNumber"]), False])["hash"]
        assert event["handoffUrl"].startswith("https://wallet.example.org/appstore-launch.html#")
        route = "/v1/notifications/" + event["id"] + "/read"
        assert json_request(notifyurl + route, {"read": True}, SECOND, "POST")[0] == 404
        assert json_request(notifyurl + route, {"read": True}, FIRST, "POST")[0] == 200

        # The production Wallet receiver validates the generated fragment using real execution RPC reads.
        wallet_conf = {"network": {"chainId": 420}, "appstoreLaunch": {
            **pin, "schema": "420-appstore-launch-v1", "releases": releases}}
        subprocess.run(["node", str(ROOT / "notifications/qualification/wallet.mjs"),
                        rpcurl, event["handoffUrl"], json.dumps(wallet_conf)], check=True, timeout=15)
        if os.environ.get("NOTIFICATIONS_BROWSER") == "1":
            subprocess.run(["node", str(ROOT / "notifications/qualification/browser.mjs"), notifyurl, FIRST, SECOND],
                           check=True, timeout=25)

        stop(indexer_process)
        wait(lambda: json_request(notifyurl + "/readyz")[0] == 503, "Indexer outage readiness")
        assert len(feed()) == 1 and feed()[0].get("handoffUrl", "") == ""
        process([indexer], "indexer-restart", indexenv)
        wait(lambda: json_request(notifyurl + "/readyz")[0] == 200, "Indexer recovery")
        stop(notifications_process)
        process([notifications], "notifications-restart", notifyenv)
        wait(lambda: json_request(notifyurl + "/readyz")[0] == 200, "inbox restart")
        assert len(feed()) == 1 and feed()[0]["id"] == event["id"] and feed()[0]["read"]

        assert preferences(False) == 200
        publish(2, "c")
        rpc("anvil_mine", ["0x5"])
        consensus_status()
        wait(lambda: feed()[0]["canonicality"] == "superseded", "finalized supersession after opt-out")
        assert len(feed()) == 1 and not feed(SECOND)
        print("PASS: actual binaries, authenticated owner isolation, finalized reorg replay, Wallet resolution, outage, restart and opt-out")


if __name__ == "__main__":
    run(sys.argv[1], sys.argv[2], Path(sys.argv[3]))
