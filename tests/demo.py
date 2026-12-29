"""为 README 录制隔离版本。配对、文件传输和收件均用真实服务，仅替换前台应用名称。"""
from io import BytesIO
from pathlib import Path
from PIL import Image
from playwright.sync_api import expect, sync_playwright
import receiver
from phase1 import pair

out = receiver.repo / 'docs' / 'media'
out.mkdir(exist_ok=True)
frames, delays = [], []


def frame(delay):
    m.wait_for_timeout(550)
    assert m.inner_text('#host') == '书房电脑'
    assert m.inner_text('#current') == '粘贴到 记事本'
    assert m.locator('#work').is_visible()
    frames.append(Image.open(BytesIO(m.screenshot(scale='css'))))
    delays.append(delay)


def anonymous(route):
    response = route.fetch()
    data = response.json()
    if response.status == 200:
        data['app'] = 'notepad'
    route.fulfill(response=response, json=data)


with receiver.running(), sync_playwright() as pw:
    browser = pw.chromium.launch(channel='msedge', headless=True)
    d = browser.new_page(locale='zh-CN',viewport={'width': 1060, 'height': 710}, color_scheme='light')
    m = browser.new_page(locale='zh-CN',viewport={'width': 390, 'height': 740}, is_mobile=True,
                         has_touch=True, color_scheme='dark')
    m.route('**/api/status', anonymous)
    d.goto(receiver.pc)
    d.click('#settings')
    d.fill('#computerName', '书房电脑')
    d.click('#saveSettings')
    expect(d.locator('#name')).to_have_text('书房电脑')
    pair(d, m)
    d.click('#deviceList button')
    d.fill('#deviceName', '我的手机')
    d.click('#deviceForm button')
    expect(d.locator('#deviceList')).to_contain_text('我的手机')
    frame(2800)
    m.tap('#skipGuide')
    frame(1400)
    files = [{'name': name+'.txt', 'mimeType':'text/plain', 'buffer': text.encode()}
             for name, text in [('周末采购清单','面包、牛奶、苹果'),('露营装备','帐篷、睡袋、手电'),('阅读笔记','读到第三章')]]
    with m.expect_file_chooser() as chooser:
        m.tap('#file')
    chooser.value.set_files(files)
    expect(m.locator('#queue button')).to_have_count(3)
    frame(2900)
    m.locator('#queue button').last.tap()
    expect(m.locator('#queue button')).to_have_count(2)
    frame(2400)
    m.tap('#upload')
    expect(m.locator('#msg')).to_contain_text('已保存 2 个文件')
    frame(2800)
    expect(d.locator('#receipts')).to_contain_text('周末采购清单')
    for file in files[:2]:
        assert (receiver.run/'Inbox'/file['name']).read_bytes() == file['buffer']
    assert not (receiver.run/'Inbox'/files[2]['name']).exists()
    expect(d.locator('#last')).to_be_empty(timeout=5000)
    expect(d.locator('#connect')).to_be_hidden()
    expect(d.locator('#name')).to_have_text('书房电脑')
    expect(d.locator('#deviceList button strong')).to_have_text('我的手机')
    d.mouse.move(1, 1)
    d.wait_for_timeout(600)
    d.screenshot(path=out/'desktop.png')
    m.emulate_media(color_scheme='light')
    m.fill('#draft', '采购清单发到电脑了。')
    frame(3200)
    m.screenshot(path=out/'phone.png', scale='css')
    frames[0].save(out/'send.gif',save_all=True,append_images=frames[1:],duration=delays,loop=0)
    assert 15000 <= sum(delays) <= 30000
    print('PASS real loopback transfer, bytes verified, demo',sum(delays),'ms')
    d.click('#settings')
    d.click('#update')
    expect(d.locator('#supportNote')).not_to_contain_text('正在检查',timeout=7000)
    print('Manual update result:',d.inner_text('#supportNote'))
    browser.close()
