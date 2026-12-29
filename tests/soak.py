"""Exercise a paired release binary on loopback without touching the clipboard."""
import argparse
import json
import time
import uuid

import win32api
import win32con
import win32process
from playwright.sync_api import sync_playwright

import receiver
from phase1 import pair


def sample(seconds):
    # One unique file per minute. A duplicate or partial write leaves an extra entry.
    with receiver.running(), sync_playwright() as pw:
        browser = pw.chromium.launch(channel='msedge')
        pc = browser.new_page(locale='zh-CN')
        phone = browser.new_page(locale='zh-CN')
        pc.goto(receiver.pc)
        pair(pc, phone)
        process = win32api.OpenProcess(win32con.PROCESS_QUERY_INFORMATION |
                                       win32con.PROCESS_VM_READ, False, receiver.app.pid)
        inbox = receiver.run / 'Inbox'
        log = receiver.run / 'soak.jsonl'
        print('Log:', log, flush=True)
        errors = []
        phone.on('requestfailed', lambda req: errors.append(req.failure) if '/api/' in req.url else None)
        sent = 0
        start = next_upload = time.monotonic()
        with log.open('x', encoding='utf-8') as stream:
            while True:
                now = time.monotonic()
                if now >= next_upload:
                    name = f'sample-{sent:05}.txt'
                    payload = uuid.uuid4().hex.encode()
                    phone.set_input_files('#files', {'name': name, 'mimeType': 'text/plain',
                                                     'buffer': payload})
                    with phone.expect_response('**/api/file?*') as result:
                        phone.click('#upload')
                    assert result.value.ok, result.value.status
                    assert (inbox / name).read_bytes() == payload
                    sent += 1
                    next_upload = now + 60
                row = dict(seconds=round(now - start, 2), sent=sent,
                           files=sum(1 for _ in inbox.iterdir()), failed_requests=len(errors),
                           state=phone.inner_text('#state'),
                           working_set=win32process.GetProcessMemoryInfo(process)['WorkingSetSize'])
                print(json.dumps(row, ensure_ascii=False), file=stream, flush=True)
                assert row['state'] == '已连接' and not errors and row['files'] == sent, row
                if now - start >= seconds:
                    break
                phone.wait_for_timeout(min(5000, max(1, int((start + seconds - now) * 1000))))
        browser.close()
        print('PASS loopback sample', row)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--seconds', required=True, type=int)
    args = parser.parse_args()
    if args.seconds <= 0:
        parser.error('duration must be positive')
    sample(args.seconds)
