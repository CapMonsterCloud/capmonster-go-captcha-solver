"""Runs every example from examples/index.json against a local mock of the CapMonster Cloud API.

No real network calls and no API key are needed. The check works on a temporary COPY of the module:
  * the SDK there has two substitutions only: DefaultServiceURL points to the mock and the polling pauses are 0;
  * every example (as is, and with its commented own-proxy block uncommented) is built from that copy
    and started with CAPMONSTER_API_KEY=test-key.
The mock validates every createTask body: client key, non-empty task type, no null/"undefined" values,
a valid websiteURL, proxy address and port next to proxyType (and the proxy itself in the own-proxy run).
The example must print the solution it got (a line other than "Balance:" that contains the mock values).
Files an example expects the user to provide (e.g. ImageToTextFromFile("image.png")) are created as dummies.

Run from the repository root with Go installed: python3 .github/scripts/run_examples.py
"""
import json
import os
import pathlib
import re
import shutil
import subprocess
import sys
import tempfile
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import urlparse

ROOT = pathlib.Path(__file__).resolve().parents[2]
errors = []
created = []
problems = []


def validate_request(body):
    found = []
    if not isinstance(body.get("clientKey"), str) or not body["clientKey"]:
        found.append("clientKey is missing")
    task = body.get("task")
    if not isinstance(task, dict):
        return found + ["task is missing"]
    if not isinstance(task.get("type"), str) or not task["type"]:
        found.append("task.type is missing")
    if len(task) < 2:
        found.append(f"task {task.get('type')} has no parameters")

    def walk(value, where):
        if value is None or value in ("null", "undefined", "[object Object]"):
            found.append(f"{where} = {value!r}")
        elif isinstance(value, list):
            for i, item in enumerate(value):
                walk(item, f"{where}[{i}]")
        elif isinstance(value, dict):
            for key, item in value.items():
                walk(item, f"{where}.{key}")

    walk(task, "task")
    if "websiteURL" in task:
        parsed = urlparse(str(task["websiteURL"]))
        if parsed.scheme not in ("http", "https") or not parsed.netloc:
            found.append(f"websiteURL is not a valid http(s) URL: {task['websiteURL']!r}")
    if "proxyType" in task:
        for field in ("proxyAddress", "proxyPort"):
            if not task.get(field):
                found.append(f"proxyType is set but {field} is missing")
    return found


class MockApi(BaseHTTPRequestHandler):
    def do_POST(self):  # noqa: N802
        raw = self.rfile.read(int(self.headers.get("Content-Length", 0)))
        route = self.path.split("?")[0]
        body = {"errorId": 0}
        if route == "/getBalance":
            body = {"errorId": 0, "balance": 1.23}
        elif route == "/createTask":
            parsed = json.loads(raw)
            created.append(parsed)
            problems.extend(validate_request(parsed))
            body = {"errorId": 0, "taskId": 1}
        elif route == "/getTaskResult":
            body = {"errorId": 0, "status": "ready", "cost": 0.001,
                    "solution": {"token": "mock-token", "gRecaptchaResponse": "mock-token",
                                 "existing_token": "mock-existing-token", "captcha_voucher": "mock-voucher"}}
        payload = json.dumps(body).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(payload)))
        self.end_headers()
        self.wfile.write(payload)

    def log_message(self, *args):
        pass


def patch_sdk(path, mock_url):
    text = path.read_text(encoding="utf-8")
    if path.name == "client.go":
        text, n1 = re.subn(r'DefaultServiceURL = "[^"]*"', f'DefaultServiceURL = "{mock_url}"', text)
        text, n2 = re.subn(r"time\.NewTimer\(d\)", "time.NewTimer(0)", text)
        if n1 != 1 or n2 != 1:
            sys.exit("run_examples.py: client.go changed, update the two substitutions "
                     f"(DefaultServiceURL: {n1}, sleep timer: {n2})")
        path.write_text(text, encoding="utf-8")


def main():
    try:
        manifest = json.loads((ROOT / "examples/index.json").read_text(encoding="utf-8"))
    except Exception as exc:  # noqa: BLE001
        sys.exit(f"examples/index.json is not valid JSON: {exc}")
    sources = sorted({pathlib.Path(v) for v in manifest.values() if isinstance(v, str) and (ROOT / v).is_file()})

    server = ThreadingHTTPServer(("127.0.0.1", 0), MockApi)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    mock_url = f"http://127.0.0.1:{server.server_address[1]}"

    with tempfile.TemporaryDirectory() as tmp_name:
        tmp = pathlib.Path(tmp_name) / "module"
        shutil.copytree(ROOT, tmp, ignore=shutil.ignore_patterns(".git", ".github", "node_modules"))
        patch_sdk(tmp / "client.go", mock_url)

        # Own-proxy variants live next to the originals as examples/<name>_proxy/main.go.
        variants = {}  # label -> (binary name, original example dir)
        for rel in sources:
            name = rel.parent.name
            text = (ROOT / rel).read_text(encoding="utf-8")
            if re.search(r"[\u0400-\u04FF]", text):
                errors.append(f"{rel}: contains Cyrillic text")
            variants[str(rel)] = (name, rel.parent)
            lines = text.splitlines()
            kept = [line for line in lines if line.strip() not in ("/*", "*/")]
            if len(kept) != len(lines):
                proxy_dir = tmp / rel.parent.parent / f"{name}_proxy"
                proxy_dir.mkdir()
                (proxy_dir / "main.go").write_text("\n".join(kept) + "\n", encoding="utf-8")
                variants[f"{rel} (own-proxy block uncommented)"] = (f"{name}_proxy", rel.parent)

        bin_dir = pathlib.Path(tmp_name) / "bin"
        bin_dir.mkdir()
        build = subprocess.run(["go", "build", "-o", str(bin_dir), "./examples/..."], cwd=tmp,
                               capture_output=True, text=True)
        if build.returncode != 0:
            sys.exit(f"examples do not build against the SDK:\n{build.stdout}{build.stderr}")

        runs = 0
        for label, (binary, original_dir) in variants.items():
            created.clear()
            problems.clear()
            for dummy in re.findall(r'FromFile\("([^"]+)"\)', (ROOT / original_dir / "main.go").read_text(encoding="utf-8")):
                if not (tmp / original_dir / dummy).exists():
                    (tmp / original_dir / dummy).write_bytes(b"\x89PNG\r\n\x1a\n dummy")
            uncommented = label.endswith("uncommented)")
            try:
                done = subprocess.run([str(bin_dir / binary)], cwd=tmp / original_dir, timeout=60,
                                      env={**os.environ, "CAPMONSTER_API_KEY": "test-key"},
                                      capture_output=True, text=True)
            except subprocess.TimeoutExpired:
                errors.append(f"{label}: timed out")
                continue
            runs += 1
            solution = [line for line in done.stdout.splitlines() if not line.startswith("Balance:") and "mock-" in line]
            if done.returncode != 0:
                errors.append(f"{label}: exit {done.returncode}\n{(done.stdout + done.stderr)[-600:]}")
            elif not created or created[0].get("clientKey") != "test-key":
                errors.append(f"{label}: key is not taken from CAPMONSTER_API_KEY")
            elif problems:
                errors.append(f"{label}: invalid createTask request: {'; '.join(problems)}")
            elif uncommented and "proxyType" not in created[-1]["task"]:
                errors.append(f"{label}: own-proxy block is uncommented but the request has no proxy")
            elif not solution:
                errors.append(f"{label}: no solution was printed\n{done.stdout[-400:]}")
    server.shutdown()

    if errors:
        print("\n".join(errors))
        sys.exit(1)
    print(f"OK: {len(sources)} manifest examples, {runs} runs against the mock API")


main()
