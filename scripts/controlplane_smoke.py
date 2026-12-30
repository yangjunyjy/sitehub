"""Exercise real etcd, the service bootstrap/proxies and gateway without databases.

Set ETCD_TEST_ENDPOINT to a disposable etcd HTTP/gRPC endpoint, or set
SMOKE_ETCD_BINARY to start an isolated server and also test outage recovery. Build gateway,
tests/e2e/lifecycle and tools/configctl into CONTROLPLANE_SMOKE_BIN first.
Every run owns a random namespace and cleans its keys and child processes.
"""
import base64
import json
import os
from pathlib import Path
import socket
import subprocess
import sys
import time
from urllib.error import HTTPError
from urllib.request import Request, urlopen
import uuid


ROOT = Path(__file__).resolve().parents[1]


def free_port():
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        return sock.getsockname()[1]


def main():
    endpoint = os.environ.get("ETCD_TEST_ENDPOINT", "http://127.0.0.1:2379").rstrip("/")
    if "://" not in endpoint:
        endpoint = "http://" + endpoint
    binaries = Path(os.environ.get("CONTROLPLANE_SMOKE_BIN", ROOT / ".tmp/etcd-test-tools"))
    suffix = ".exe" if os.name == "nt" else ""
    namespace = "proxy-" + uuid.uuid4().hex
    run = ROOT / ".tmp/controlplane-smoke" / namespace
    run.mkdir(parents=True)
    prefix = "/sitehub-integration/"
    config_prefix = prefix + "config/" + namespace + "/SITEHUB/"
    registry_prefix = prefix + "registry/" + namespace + "/SITEHUB/"
    config_key = config_prefix + "lifecycle-api.yaml"
    routes_key = prefix + "gateway/" + namespace
    children, logs, checks = [], [], []
    server_fixture = None

    def encode(value):
        return base64.b64encode(value.encode()).decode()

    def etcd(path, payload):
        request = Request(endpoint + "/v3/" + path, data=json.dumps(payload).encode(),
                          headers={"Content-Type": "application/json"}, method="POST")
        with urlopen(request, timeout=5) as response:
            return json.load(response)

    def put(key, content, lease="0"):
        return etcd("kv/put", {"key": encode(key), "value": encode(content), "lease": lease})

    def records(key, recursive=False):
        payload = {"key": encode(key)}
        if recursive:
            payload["range_end"] = encode(key[:-1] + chr(ord(key[-1]) + 1))
        return etcd("kv/range", payload).get("kvs", [])

    def request(url, host=None):
        try:
            with urlopen(Request(url, headers={"Host": host} if host else {}), timeout=3) as response:
                return response.status, response.read()
        except HTTPError as error:
            return error.code, error.read()

    def wait(description, test, timeout=12):
        deadline = time.monotonic() + timeout
        while time.monotonic() < deadline:
            try:
                if test():
                    checks.append(description)
                    print("PASS", description, flush=True)
                    return
            except (OSError, ValueError, KeyError):
                pass
            time.sleep(.1)
        raise AssertionError(description + "; inspect logs in " + str(run))

    def spawn(name, config):
        path = run / (name + ".json")
        path.write_text(json.dumps(config), encoding="utf-8")
        log = (run / (name + ".log")).open("wb")
        logs.append(log)
        child = subprocess.Popen([str(binaries / (name + suffix)), "-f", str(path)], cwd=ROOT,
                                 stdout=log, stderr=log, creationflags=getattr(subprocess, "CREATE_NO_WINDOW", 0))
        children.append(child)
        return child

    try:
        if os.environ.get("SMOKE_ETCD_BINARY"):
            # Embedded Python distributions may omit the script directory.
            sys.path.insert(0, str(Path(__file__).resolve().parent))
            from governance_smoke import Harness
            server_fixture = Harness(ROOT, run, {})
            server_fixture.start_etcd()
            endpoint = server_fixture.etcd_url
        # Verify real seed initialization, preservation and explicit CAS replacement.
        seed_env = {**os.environ, "ETCD_ENDPOINT": endpoint, "CONTROL_NAMESPACE": namespace,
                    "CONTROL_GROUP": "SITEHUB", "CONTROL_PREFIX": prefix.rstrip("/")}
        command = [str(binaries / ("configctl" + suffix)), "--dir", str(ROOT / "deploy/etcd/config")]
        subprocess.run(command, env=seed_env, cwd=ROOT, check=True, capture_output=True)
        blog_key = config_prefix + "blog-api.yaml"
        put(blog_key, "Runtime:\n  Maintenance: true\n")
        subprocess.run(command, env=seed_env, cwd=ROOT, check=True, capture_output=True)
        assert base64.b64decode(records(blog_key)[0]["value"]) == b"Runtime:\n  Maintenance: true\n"
        subprocess.run(command + ["--overwrite"], env=seed_env, cwd=ROOT, check=True, capture_output=True)
        expected = (ROOT / "deploy/etcd/config/blog-api.yaml").read_bytes()
        assert base64.b64decode(records(blog_key)[0]["value"]) == expected
        print("PASS real configuration seed, preserve and explicit overwrite", flush=True)
        checks.append("real configuration seed, preserve and explicit overwrite")

        api_port, gateway_port, admin_port = free_port(), free_port(), free_port()
        connection = {"Provider": "etcd", "Endpoints": [endpoint], "Prefix": prefix.rstrip("/"), "Namespace": namespace,
                      "Group": "SITEHUB", "DialTimeout": "1s", "RequestTimeout": "1s", "LeaseTTL": 5}
        runtime = {"Runtime": {"Maintenance": False, "MaxConcurrentRequests": 100}}
        put(config_key, json.dumps(runtime))
        api = spawn("lifecycle-api", {
            "Name": "lifecycle-api", "Host": "127.0.0.1", "Port": api_port, "Mode": "test",
            "Log": {"Mode": "console", "Level": "error"}, "ControlPlane": connection,
            "Registry": {"Enabled": True, "AdvertiseIP": "127.0.0.1", "AllowLoopback": True, "MaxStale": "2s"},
            "ConfigCenter": {"Enabled": True, "Key": "lifecycle-api.yaml"},
            "Shutdown": {"WrapUpTime": "10s", "WaitTime": "20s"},
        })
        api_url = f"http://127.0.0.1:{api_port}"
        wait("service bootstrap reads remote config and registers a leased instance",
             lambda: request(api_url + "/readyz")[0] == 200 and len(records(registry_prefix + "lifecycle-api/", True)) == 1)
        record = records(registry_prefix + "lifecycle-api/", True)[0]
        assert int(record["lease"]) != 0
        manifest = run / "routes.json"
        manifest.write_text(json.dumps({"version": 1, "upstreams": {"fixture": {
            "service": "lifecycle-api", "connect_timeout_ms": 1000, "response_header_timeout_ms": 3000,
            "io_timeout_ms": 3000, "health_path": "/readyz", "health_interval_ms": 200,
            "health_timeout_ms": 500, "health_failures": 1,
        }}, "routes": [{"id": "fixture", "host": "sitehub.test", "paths": ["/*"], "priority": 1, "upstream": "fixture"}]}), encoding="utf-8")
        spawn("gateway", {"Name": "gateway", "Source": "etcd", "Listen": f"127.0.0.1:{gateway_port}",
            "Manifest": str(manifest), "Log": {"Mode": "console", "Level": "error"},
            "Admin": {"Listen": f"127.0.0.1:{admin_port}", "Key": "integration-control-key-32-characters", "AllowedCIDRs": ["127.0.0.1/32"]},
            "Etcd": {"Endpoints": [endpoint], "Key": routes_key}, "ControlPlane": connection,
            "Discovery": {"Enabled": True, "MaxStale": "2s"}, "HTTP": {"ShutdownTimeout": "1s"}})
        gateway_url = f"http://127.0.0.1:{gateway_port}/test/pid"
        wait("gateway discovers the API through the registry proxy",
             lambda: request(gateway_url, "sitehub.test") == (200, str(api.pid).encode()))

        def status():
            return json.loads(request(api_url + "/internal/governance")[1])

        put(config_key, json.dumps({"Runtime": {"Maintenance": True, "MaxConcurrentRequests": 100}}))
        wait("configuration watch enables maintenance through the gateway", lambda: request(gateway_url, "sitehub.test")[0] == 503)
        applied = status()["appliedVersion"]
        put(config_key, json.dumps({"Runtime": {"MaxConcurrentRequests": -1}}))
        wait("invalid runtime config is rejected", lambda: bool(status().get("lastError")))
        assert status()["appliedVersion"] == applied
        put(config_key, json.dumps({"Port": 9999, "Runtime": {"Maintenance": False}}))
        wait("static config changes require restart", lambda: "restart required" in status().get("lastError", ""))
        put(config_key, json.dumps(runtime))
        wait("valid config recovers traffic", lambda: not status().get("lastError") and request(gateway_url, "sitehub.test")[0] == 200)
        etcd("kv/deleterange", {"key": encode(config_key)})
        wait("deleted config preserves the last applied snapshot", lambda: "deleted or empty" in status().get("lastError", ""))
        assert request(gateway_url, "sitehub.test")[0] == 200
        put(config_key, json.dumps(runtime))
        wait("republished config clears rejection", lambda: not status().get("lastError"))

        record = records(registry_prefix + "lifecycle-api/", True)[0]
        etcd("kv/deleterange", {"key": record["key"]})
        wait("authoritative empty discovery removes the live API", lambda: request(gateway_url, "sitehub.test")[0] == 503)
        assert request(api_url + "/readyz")[0] == 200
        etcd("kv/put", {"key": record["key"], "value": record["value"], "lease": record["lease"]})
        wait("discovery recovery restores the API", lambda: request(gateway_url, "sitehub.test")[0] == 200)
        if server_fixture:
            server_fixture.stop_etcd()
            wait("registry outage expires stale gateway addresses", lambda: request(gateway_url, "sitehub.test")[0] == 503)
            assert request(api_url + "/readyz")[0] == 200
            time.sleep(6)  # Exceed the fixture's five-second registration lease.
            server_fixture.start_etcd()
            wait("etcd restart recovers registration, discovery and config watch",
                 lambda: not status().get("lastError") and request(gateway_url, "sitehub.test")[0] == 200,
                 timeout=25)
        api.kill()
        api.wait(timeout=5)
        wait("crashed service lease expires and removes its instance", lambda: not records(registry_prefix + "lifecycle-api/", True))
        assert request(gateway_url, "sitehub.test")[0] == 503
        (run / "result.json").write_text(json.dumps({"passed": True, "checks": checks}, indent=2), encoding="utf-8")
    finally:
        for child in reversed(children):
            if child.poll() is None:
                child.terminate()
                child.wait(timeout=10)
        for log in logs:
            log.close()
        try:
            for key in (config_prefix, registry_prefix):
                etcd("kv/deleterange", {"key": encode(key), "range_end": encode(key[:-1] + "0")})
            etcd("kv/deleterange", {"key": encode(routes_key)})
        except OSError as error:
            print("Cleanup could not reach the disposable server:", type(error).__name__, flush=True)
        finally:
            if server_fixture:
                server_fixture.close()
        print("Artifacts:", run, flush=True)


if __name__ == "__main__":
    main()
