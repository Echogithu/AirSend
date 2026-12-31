"""Record the phone UI beside an isolated Edge text field. No microphone is used."""
import argparse
from io import BytesIO

from PIL import Image
from playwright.sync_api import expect, sync_playwright

import receiver
from integration import focus_edge
from phase1 import pair

TARGET = """<!doctype html><meta charset="utf-8">
<style>
body {margin:0;background:#f5f5f7;color:#1d1d1f;font:17px/1.6 "Microsoft YaHei",sans-serif}
main {margin:24px 16px 0;height:352px;padding:24px;background:white;border-radius:24px}
header {display:flex;align-items:center;justify-content:space-between;height:48px;padding:0 20px;background:white;border-bottom:1px solid #e8e8e9}
small {font-size:14px;color:#626267}
h1 {font-size:22px;line-height:44px;margin:0 0 24px}
textarea {font:inherit;font-size:19px;color:inherit;resize:none;width:100%;height:284px;
border:0;background:#f5f5f7;outline:2px solid #0071e3;border-radius:12px;box-sizing:border-box;padding:16px}
footer {margin:16px 20px;text-align:center}
</style>
<header><b>Windows</b><small>Microsoft Edge</small></header>
<main><h1>周末计划</h1><textarea placeholder="在这里记下安排"></textarea></main>
<footer><small></small></footer>
<script>
window.trustedPastes = 0
document.querySelector('textarea').onpaste = e => { if (e.isTrusted) trustedPastes++ }
</script>"""


def record(native, en=False, output=None):
    locale = 'en-US' if en else 'zh-CN'
    computer = 'Home PC' if en else '书房电脑'
    message = 'Let’s meet at the park on Saturday.' if en else '周六去公园，记得带上相机。'
    destination = 'Paste in Microsoft Edge' if en else '粘贴到 Microsoft Edge'
    locked = 'Locked · Microsoft Edge' if en else '已锁定 · Microsoft Edge'
    with receiver.running(), sync_playwright() as pw:
        headless = pw.chromium.launch(channel='msedge')
        desk = headless.new_page(locale=locale)
        phone = headless.new_page(locale=locale, viewport={'width': 390, 'height': 555},
                                  is_mobile=True, has_touch=True, color_scheme='light')
        edge = pw.chromium.launch(channel='msedge', headless=False) if native else headless
        target = edge.new_page(viewport={'width': 390, 'height': 555})
        target.set_content(TARGET)
        if en:
            target.locator('h1').evaluate("el => el.textContent='Weekend plans'")
            target.locator('textarea').evaluate("el => el.placeholder='Add a note'")
        caption = '示例文字 · Windows 实际粘贴' if native else '操作示意 · 模拟听写和电脑粘贴'
        if en:
            caption = 'Sample text · Windows paste' if native else 'Simulated dictation and paste'
        target.locator('footer small').evaluate('(el, text) => el.textContent = text', caption)
        field = target.locator('textarea')
        desk.goto(receiver.pc)
        desk.click('#settings')
        desk.fill('#computerName', computer)
        desk.click('#saveSettings')
        expect(desk.locator('#name')).to_have_text(computer)

        if native:
            focus_edge(target, 'textarea')
        else:
            def status(route):
                response = route.fetch()
                data = response.json()
                if response.status == 200:
                    data['app'], data['window'] = 'msedge', 'preview'
                route.fulfill(response=response, json=data)

            def simulate(route):
                payload = route.request.post_data_json
                assert payload['text'] == message and payload['window'] == 'preview'
                field.fill(payload['text'])
                route.fulfill(json={'msg': '已请求粘贴'})

            phone.route('**/api/status', status)
            phone.route('**/api/send', simulate)

        pair(desk, phone, temporary=True)
        if phone.is_visible('#skipGuide'):
            phone.tap('#skipGuide')
        expect(phone.locator('#current')).to_have_text(destination)
        if native:
            phone.tap('#lock')
            expect(phone.locator('#current')).to_have_text(locked)
        frames, delays = [], []

        def capture(duration):
            phone.wait_for_timeout(550)
            assert phone.inner_text('#host') == computer
            assert phone.inner_text('#current') in (destination, locked)
            assert phone.locator('#send').bounding_box()['y'] < 500
            frame = Image.new('RGB', (780, 555))
            for x, page in [(0, phone), (390, target)]:
                frame.paste(Image.open(BytesIO(page.screenshot(scale='css'))), (x, 0))
            frames.append(frame)
            delays.append(duration)

        expect(field).to_have_value('')
        capture(1500)
        for text in ['Let’s meet at the park' if en else '周六去公园，', message]:
            phone.fill('#draft', text)
            capture(1000 if text != message else 1600)
        expect(field).to_have_value('')
        if native:
            assert target.evaluate("document.hasFocus() && document.activeElement.tagName === 'TEXTAREA'")
        button = phone.locator('#send').bounding_box()
        phone.mouse.move(button['x'] + button['width'] / 2, button['y'] + button['height'] / 2)
        phone.mouse.down()
        capture(450)
        with phone.expect_response('**/api/send') as result:
            phone.mouse.up()
        assert result.value.ok
        expect(field).to_have_value(message)
        assert target.evaluate('trustedPastes') == int(native)
        expect(phone.locator('#draft')).to_have_value('')
        capture(2600)
        expect(phone.locator('#msg')).to_be_empty(timeout=6000)
        capture(1800)
        out = output or receiver.root / ('paste-windows.gif' if native else 'paste-preview.gif')
        frames[0].save(out, save_all=True, append_images=frames[1:], duration=delays, loop=0)
        print('PASS', caption, out)
        if native:
            edge.close()
        headless.close()


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--desktop', action='store_true',
                        help='Use a dedicated Windows test desktop. Takes focus and uses the clipboard.')
    parser.add_argument('--en', action='store_true', help='Capture English controls and sample text.')
    args = parser.parse_args()
    record(args.desktop, en=args.en)
