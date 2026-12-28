"""隔离的回环接收端。浏览器测试共享启动、版本检查和退出逻辑。"""
from contextlib import contextmanager
import json
import os
from pathlib import Path
import socket
import subprocess
import time
import urllib.request
import uuid

repo = Path(__file__).resolve().parents[1]
root = repo / '.checks'
run = root / uuid.uuid4().hex
exe = os.path.abspath(os.environ.get('AIRSEND_TEST_EXE') or
                      os.environ.get('VOICEDROP_TEST_EXE') or repo / 'dist/轻送 AirSend.exe')
pc = 'http://127.0.0.1:19766/'
mobile = 'http://127.0.0.1:19765/'
client = urllib.request.build_opener(urllib.request.ProxyHandler({}))
app = None


def command(action):
    request = urllib.request.Request(pc + 'api/' + action, b'{}',
                                     headers={'X-VoiceDrop': '1', 'Origin': pc[:-1]})
    with client.open(request, timeout=2) as response:
        assert response.headers['X-VoiceDrop'] == 'local'
        return json.load(response)


def start(https=False):
    global app
    for port in (19765, 19766):
        with socket.socket() as probe:
            probe.bind(('127.0.0.1', port))
    args = [exe, '-ip', '127.0.0.1', '-port', '19765', '-local', '19766',
            '-data', str(run), '-quiet']
    if https:
        args.append('-https')
    app = subprocess.Popen(args, creationflags=subprocess.CREATE_NO_WINDOW)
    for _ in range(40):
        if app.poll() is not None:
            raise RuntimeError('测试接收端启动失败')
        try:
            actual = command('preferences')['version']
        except OSError:
            time.sleep(.1)
            continue
        notes = (repo / 'CHANGELOG.md').read_text(encoding='utf-8')
        newest = next(line.split()[1] for line in notes.splitlines() if line.startswith('## '))
        if actual != newest:
            raise RuntimeError(f'{exe} 是 {actual}，更新日志最新为 {newest}。请重新构建或设置 AIRSEND_TEST_EXE。')
        return
    raise RuntimeError('测试接收端未就绪')


def stop():
    if app is None or app.poll() is not None:
        return
    try:
        assert command('exit')['ok']
        app.wait(timeout=4)
    finally:
        if app.poll() is None:
            app.terminate()
            app.wait(timeout=4)


@contextmanager
def running(https=False):
    try:
        start(https)
        yield
    finally:
        stop()
