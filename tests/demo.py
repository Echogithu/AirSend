"""Capture both README languages with an isolated receiver. No live clipboard, pairing data or microphone."""
from io import BytesIO

from PIL import Image
from playwright.sync_api import expect, sync_playwright

import receiver
from phase1 import pair
from paste_demo import record

MEDIA = receiver.repo / 'docs' / 'media'


def screenshot(page, clip=None):
    return Image.open(BytesIO(page.screenshot(scale='css', clip=clip))).convert('RGB')


def save_demo(path, frames):
    images, times = zip(*frames)
    images[0].save(path, save_all=True, append_images=images[1:], duration=times, loop=0)
    print('PASS', path.name, len(images), 'frames', sum(times), 'ms')


def anonymous(route):
    response = route.fetch()
    data = response.json()
    if response.ok:
        data.update(app='notepad', window='preview')
    route.fulfill(response=response, json=data)


def record_files(browser, en, out):
    locale = 'en-US' if en else 'zh-CN'
    pc = 'Home PC' if en else '书房电脑'
    phone = 'My phone' if en else '我的手机'
    text = 'Saturday at 9:30. Meet at the west gate.' if en else '周六上午 9:30，公园西门见。'
    d = browser.new_page(locale=locale, viewport={'width': 968, 'height': 710}, color_scheme='light')
    m = browser.new_page(locale=locale, viewport={'width': 390, 'height': 710}, is_mobile=True,
                         has_touch=True, color_scheme='dark')
    errors = []
    for page in (d, m):
        page.on('pageerror', lambda e: errors.append(str(e)))
        page.set_default_timeout(8000)
    m.route('**/api/status', anonymous)
    d.goto(receiver.pc)
    d.click('#settings')
    d.fill('#computerName', pc)
    d.click('#saveSettings')
    expect(d.locator('#name')).to_have_text(pc)
    pair(d, m)
    d.click('#deviceList button')
    d.fill('#deviceName', phone)
    d.click('#deviceForm button')
    expect(d.locator('#recipient')).to_have_text(phone)
    m.tap('#skipGuide')
    if m.is_visible('#dismissBookmark'):
        m.tap('#dismissBookmark')
    expect(m.locator('#current')).to_have_text('Paste in Notepad' if en else '粘贴到 记事本')
    d.mouse.move(1, 1)

    def ready():
        m.wait_for_timeout(550)
        assert m.inner_text('#host') == pc and d.inner_text('#name') == pc
        assert m.inner_text('#current') == ('Paste in Notepad' if en else '粘贴到 记事本')
        assert d.inner_text('#recipient') == phone and d.locator('#connect').is_hidden()
        assert m.is_visible('#work') and not d.is_visible('#request')
        for page in (d, m):
            assert page.evaluate('document.documentElement.scrollWidth <= innerWidth')
            if en:
                assert not any('\u4e00' <= c <= '\u9fff' for c in page.inner_text('body')), page.inner_text('body')

    files = [('Picnic list', 'Tea, fruit, sandwiches'), ('Trail notes', 'Follow the river'),
             ('Draft', 'Revise later')] if en else [
             ('野餐清单', '茶、水果、三明治'), ('徒步路线', '沿着河边走'), ('草稿', '待修改')]
    uploads = [dict(name=name+'.txt', mimeType='text/plain', buffer=content.encode())
               for name, content in files]
    frames = []

    def mobile_frame(ms):
        ready()
        frames.append((screenshot(m), ms))

    mobile_frame(1300)
    with m.expect_file_chooser() as chooser:
        m.tap('#file')
    chooser.value.set_files(uploads)
    expect(m.locator('#queue button')).to_have_count(3)
    mobile_frame(1800)
    m.locator('#queue button').last.tap()
    expect(m.locator('#queue button')).to_have_count(2)
    mobile_frame(1700)
    m.tap('#upload')
    expect(m.locator('#msg')).to_contain_text('Saved 2 files' if en else '已保存 2 个文件')
    mobile_frame(2400)
    expect(d.locator('#receipts')).to_contain_text(uploads[0]['name'])
    inbox = receiver.run / 'Inbox'
    for file in uploads[:2]:
        assert (inbox / file['name']).read_bytes() == file['buffer']
    assert not (inbox / uploads[2]['name']).exists()
    save_demo(out / 'send.gif', frames)
    expect(d.locator('#last')).to_be_empty()
    expect(m.locator('#msg')).to_be_empty()
    m.emulate_media(color_scheme='light')
    m.fill('#draft', 'I’ll bring the sandwiches.' if en else '三明治我来准备。')
    m.locator('#draft').blur()
    ready()
    m.screenshot(path=out/'phone.png', scale='css')
    m.fill('#draft', '')
    m.locator('#draft').blur()
    m.emulate_media(color_scheme='dark')

    # Use a real, locally generated PDF so the downloaded bytes can be verified.
    pdf = receiver.run / ('Weekend plan.pdf' if en else '周末计划.pdf')
    sample = browser.new_page()
    sample.set_content('<meta charset="utf-8"><h1>'+pdf.stem+'</h1><p>'+text+'</p>')
    sample.pdf(path=pdf)
    sample.close()
    frames = []

    def both(ms):
        ready()
        left = screenshot(d, dict(x=0, y=0, width=484, height=710))
        frame = Image.new('RGB', (874, 710))
        frame.paste(left, (0, 0))
        frame.paste(screenshot(m), (484, 0))
        frames.append((frame, ms))

    d.fill('#outText', text)
    both(1600)
    cdp = d.context.new_cdp_session(d)
    box = d.locator('#outText').bounding_box()
    drag = dict(x=box['x']+50, y=box['y']+25,
                data=dict(items=[], files=[str(pdf)], dragOperationsMask=1))
    for event in ('dragEnter', 'dragOver', 'drop'):
        cdp.send('Input.dispatchDragEvent', dict(type=event, **drag))
        if event == 'dragOver':
            expect(d.locator('#dropHint')).to_be_visible()
            both(950)
    expect(d.locator('.outFile')).to_contain_text(pdf.name)
    both(1800)
    d.screenshot(path=out/'desktop.png', scale='css')
    d.click('#sendPhone')
    expect(m.locator('#outNotice')).to_be_visible()
    expect(d.locator('#outPending')).to_be_visible()
    both(1650)
    m.tap('#outNotice')
    expect(m.locator('#inboxText')).to_have_text(text)
    expect(m.locator('#inboxFiles a')).to_be_visible()
    expect(d.locator('#outState')).to_have_text('Opened on phone' if en else '手机已查看')
    both(2200)
    with m.expect_download() as download:
        m.tap('#inboxFiles a')
    assert download.value.path().read_bytes() == pdf.read_bytes()
    expect(m.locator('#getNote')).to_have_text('Transfer complete' if en else '传输完成')
    expect(d.locator('#outText')).to_have_value('')
    both(2400)
    save_demo(out / 'to-phone.gif', frames)
    assert not errors, errors
    print('PASS', locale, 'both directions, exact bytes and draft reset')


if __name__ == '__main__':
    base = receiver.run
    for en in (False, True):
        out = MEDIA / 'en' if en else MEDIA
        out.mkdir(parents=True, exist_ok=True)
        receiver.run = base / ('en' if en else 'zh')
        with receiver.running(), sync_playwright() as pw:
            browser = pw.chromium.launch(channel='msedge', args=['--no-proxy-server'])
            try:
                record_files(browser, en, out)
            finally:
                browser.close()
        receiver.run = receiver.run / 'paste'
        record(False, en=en, output=out/'paste-preview.gif')
