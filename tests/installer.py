"""只接受隔离构建。使用项目下的独立数据、端口，不写快捷方式、启动项或卸载注册表。"""
import hashlib
import json
from pathlib import Path
import socket
import subprocess
import sys
import time
import urllib.request
import uuid

root = Path(__file__).resolve().parents[1]
build = Path(sys.argv[1]).resolve()
setup = build / "AirSend-TestSetup.exe"
test = root / ".checks" / uuid.uuid4().hex
target = test / "app"
data = test / "data"
app = target / "轻送 AirSend.exe"
url = "http://127.0.0.1:19886"
http = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def api(action, **fields):
    req = urllib.request.Request(url + "/api/" + action, json.dumps(fields).encode(),
                                 headers={"Origin": url, "X-VoiceDrop": "1"})
    with http.open(req, timeout=3) as response:
        assert response.headers.get('X-VoiceDrop') == 'local'
        return json.load(response)


def install(*options, success=True):
    log = test / (uuid.uuid4().hex + ".log")
    code = subprocess.run([setup, "/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART",
                           "/DIR=" + str(target), "/LOG=" + str(log), *options], timeout=45).returncode
    assert code == (0 if success else 10), (code, log)


def verify():
    assert api("health", text=str(app))["ok"]
    assert api("status")["count"] == 1
    assert api("preferences")["computer"] == "测试电脑"
    assert all(f.read_bytes() == content for f, content in saved.items())


for port in (19885, 19886):
    with socket.socket() as probe:
        probe.bind(("127.0.0.1", port))
data.mkdir(parents=True)
(data / "Inbox").mkdir()
(data / "Inbox" / "sample.txt").write_text("test")
key = "lan:" + hashlib.sha256(uuid.uuid4().bytes).hexdigest()
(data / "devices.json").write_text(json.dumps({key: int(time.time()) + 3600}))
try:
    install()
    api("configure", text="测试电脑")
    saved = {f: f.read_bytes() for f in data.rglob("*") if f.is_file()}
    verify()
    subprocess.run([app, "-quiet", "-local", "19886", "-port", "19885", "-ip", "127.0.0.1",
                    "-data", str(data)], timeout=5, check=True)
    verify()
    install()
    verify()
    print("PASS install, duplicate launch, running upgrade, pairing, inbox and preferences")
    original = app.read_bytes()
    install("/FAILHEALTH=1", success=False)
    assert app.read_bytes() == original
    time.sleep(1)
    verify()
    print("PASS startup failure recovery")
    subprocess.run([target / "unins000.exe", "/VERYSILENT", "/SUPPRESSMSGBOXES",
                    "/NORESTART"], check=True, timeout=35)
    for _ in range(50):
        if not app.exists():
            break
        time.sleep(.1)
    assert not app.exists()
    assert all(f.read_bytes() == content for f, content in saved.items())
    print("PASS uninstall keeps user data")
finally:
    try:
        if api("health", text=str(app))["ok"]:
            api("exit")
    except OSError:
        pass
