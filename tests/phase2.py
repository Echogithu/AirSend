"""Use the real isolated receiver and downloaded bytes. Never read the desktop clipboard."""
import io
import zipfile
from playwright.sync_api import expect, sync_playwright

import receiver
from beta2 import language
from phase1 import pair, capture


def check(browser, engine):
    desk = browser.new_page(locale='zh-CN', viewport={'width': 1100, 'height': 800})
    def phone():
        return browser.new_page(locale='zh-CN', viewport={'width': 390, 'height': 844},
                                is_mobile=True, has_touch=True, color_scheme='dark',
                                user_agent="Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 Mobile/15E148 Safari/604.1")
    m, other = phone(), phone()
    # Exercise the LAN selection path without touching the Windows clipboard.
    for phone_page in (m,other):
        phone_page.add_init_script("""(() => {
          Object.defineProperty(navigator,'clipboard',{value:undefined,configurable:true})
          document.execCommand = cmd => {
            if(cmd!=='copy'||window.blockCopy)return false
            window.selectedForCopy=getSelection().toString()
            const event=new Event('copy',{cancelable:true})
            Object.defineProperty(event,'clipboardData',{value:{setData:(type,t)=>window.copied=[type,t]}})
            document.dispatchEvent(event)
            return event.defaultPrevented
          }
        })()""")
    errors = []
    for page in (desk, m, other):
        page.on('pageerror', lambda e: errors.append(str(e)))
        page.set_default_timeout(9000)
    desk.goto(receiver.pc)
    expect(desk.locator('#qr')).to_be_visible()
    pair(desk, m)
    m.click('#skipGuide')
    m.fill('#draft', 'typing')
    m.evaluate("document.getElementById('draft').setSelectionRange(2, 4)")
    text = '周六见\nhttps://example.com/?x=<test>'
    desk.fill('#outText', text)
    image = receiver.repo / 'web/icon.png'
    pdf = receiver.run / '说明.pdf'
    pdf.write_bytes(b'%PDF-1.7\n'+bytes(range(256))*64)
    if engine == 'edge':
        cdp = desk.context.new_cdp_session(desk)
        box = desk.locator('#outText').bounding_box()
        data = dict(items=[], files=[str(pdf), str(image)], dragOperationsMask=1)
        for event in ('dragEnter','dragOver','drop'):
            cdp.send('Input.dispatchDragEvent', dict(type=event, x=box['x']+18, y=box['y']+12, data=data))
            if event == 'dragOver':
                expect(desk.locator('#dropHint')).to_be_visible()
    else:
        desk.set_input_files('#pickFiles', [pdf, image])
    expect(desk.locator('.outFile')).to_have_count(2)
    desk.set_input_files('#pickFiles', pdf)
    desk.locator('.outFile .round').first.click()
    expect(desk.locator('.outFile')).to_have_count(2)
    expect(desk.locator('#outText')).to_have_value(text)
    desk.click('.outThumb')
    desk.click('#outPreview .round')
    capture(desk, engine+'-outgoing', ['#name'])
    desk.click('#sendPhone')
    expect(m.locator('#inboxBtn.unread')).to_be_visible(timeout=8000)
    expect(m.locator('#draft')).to_be_focused()
    assert m.locator('#draft').evaluate('el=>[el.selectionStart,el.selectionEnd]') == [2,4]
    m.locator('#draft').blur()
    m.click('#outNotice')
    expect(m.locator('#inboxText')).to_have_text(text)
    expect(m.locator('#inboxFiles img')).to_be_visible()
    expect(m.locator('#inboxFiles small')).to_contain_text('长按图片')
    expect(m.locator('#finishOffer')).to_be_hidden()
    expect(m.locator('#saveHint')).to_contain_text('不会自动存入相册')
    expect(m.locator('#manualCopy')).to_be_hidden()
    m.tap('#copyFromPC')
    expect(m.locator('#copyFromPC')).to_have_text('文字已复制')
    assert m.evaluate("window.copied")==['text/plain',text]
    assert m.evaluate("window.selectedForCopy")==text
    expect(m.locator('#getAll')).to_be_visible()
    m.click('#phoneInbox .round')
    expect(m.locator('#draft')).to_have_value('typing')
    m.click('#inboxBtn')
    expect(m.locator('#getAll')).to_be_visible()
    capture(m, engine+'-receive', ['#host','#current'])
    path = m.locator('#getAll').get_attribute('href')
    with m.expect_download() as event:
        m.click('#getAll')
    archive = event.value.path()
    with zipfile.ZipFile(io.BytesIO(archive.read_bytes())) as z:
        assert z.namelist() == [image.name, pdf.name]
        assert z.read(image.name) == image.read_bytes() and z.read(pdf.name) == pdf.read_bytes()
    expect(m.locator('#getNote')).to_contain_text('传输完成',timeout=8000)
    expect(desk.locator('#outText')).to_have_value('')
    expect(m.locator('#inboxFiles img')).to_be_visible()
    expect(m.locator('#inboxFiles a:visible')).to_have_count(0)
    expect(m.locator('#saveHint')).to_contain_text('「文件」')
    capture(m,engine+'-downloaded',['#host','#current'])
    assert m.request.get(receiver.mobile.rstrip('/')+path).status == 404
    assert not list(receiver.run.glob('*.part'))
    assert not receiver.command('status')['recent']
    print('PASS', engine, 'originals, ZIP, exact bytes, modal, focus, cleanup')
    m.click('#phoneInbox .round')
    desk.fill('#outText','清单')
    desk.set_input_files('#pickFiles', pdf)
    desk.click('#sendPhone')
    m.click('#outNotice')
    with m.expect_download() as event:
        m.locator('#inboxFiles a').click()
    assert event.value.suggested_filename == pdf.name
    assert event.value.path().read_bytes() == pdf.read_bytes()
    expect(desk.locator('#outText')).to_have_value('')
    expect(m.locator('#getNote')).to_contain_text('传输完成',timeout=8000)
    m.click('#phoneInbox .round')
    desk.set_input_files('#pickFiles',image)
    desk.click('#sendPhone')
    m.click('#outNotice')
    expect(m.locator('#finishOffer')).to_have_text('已保存，完成')
    capture(m,engine+'-save-photo',['#host','#current'])
    m.tap('#finishOffer')
    expect(desk.locator('#outNote')).to_have_text('手机已查看',timeout=8000)
    expect(desk.locator('.outFile')).to_have_count(0)
    desk.fill('#outText',text)
    desk.click('#sendPhone')
    m.click('#outNotice')
    expect(m.locator('#finishOffer')).to_be_hidden()
    m.emulate_media(color_scheme='light')
    capture(m,engine+'-copy-inbox',['#host','#current'])
    m.tap('#copyFromPC')
    expect(m.locator('#phoneInbox')).to_be_hidden()
    expect(desk.locator('#outNote')).to_have_text('手机已复制',timeout=8000)
    expect(m.locator('#draft')).to_have_value('typing')
    print('PASS',engine,'copy selection, draft, original preview and manual photo acknowledgement')
    desk.click('#addDevice')
    pair(desk, other, temporary=True)
    expect(desk.locator('#recipient')).to_have_text('选择手机',timeout=8500)
    desk.fill('#outText',text)
    expect(desk.locator('#sendPhone')).to_be_disabled()
    desk.click('#recipient')
    temporary=min(receiver.command('status')['devices'],key=lambda d:d['Expires'])
    desk.locator('#recipientList button').filter(has_text=temporary['Name']).click()
    desk.set_input_files('#pickFiles',image)
    expect(desk.locator('#sendPhone')).to_be_enabled()
    desk.locator('#outText').press('Control+Enter')
    expect(desk.locator('#outState')).to_be_visible()
    other.click('#outNotice')
    single=other.locator('#inboxFiles a')
    expect(single).to_be_visible()
    url=receiver.mobile.rstrip('/')+single.get_attribute('href')
    assert m.request.get(url).status==404
    expect(m.locator('#outNotice')).to_be_hidden()
    desk.click('#withdraw')
    expect(other.locator('#getNote')).to_have_text('分享已结束',timeout=8000)
    assert other.request.get(url).status==404
    expect(desk.locator('#outText')).to_have_value(text)
    expect(desk.locator('.outFile')).to_have_count(1)
    other.click('#phoneInbox .round')
    desk.click('.outFile .round')
    other.evaluate("window.blockCopy=true")
    desk.click('#sendPhone')
    other.click('#outNotice')
    expect(other.locator('#manualCopy')).to_be_hidden()
    other.tap('#copyFromPC')
    expect(other.locator('#manualCopy')).to_be_visible()
    expect(other.locator('#inboxText')).to_have_text(text)
    other.click('#declineOffer')
    expect(desk.locator('#outNote')).to_have_text('手机未接收',timeout=8000)
    expect(desk.locator('#outText')).to_have_value(text)
    language(desk,'en')
    language(other,'en')
    desk.emulate_media(color_scheme='dark')
    desk.set_viewport_size({'width':390,'height':820})
    capture(desk, engine+'-out-en', ['#name'])
    desk.click('#sendPhone')
    other.click('#outNotice')
    expect(other.locator('#copyFromPC')).to_have_text('Copy text')
    expect(other.locator('#manualCopy')).to_be_hidden()
    other.tap('#copyFromPC')
    expect(other.locator('#manualCopy')).to_contain_text('Copy')
    other.click('#finishOffer')
    expect(desk.locator('#outText')).to_have_value('')
    expect(desk.locator('#outNote')).to_have_text('Opened on phone')
    expect(desk.locator('#sendPhone')).to_be_disabled()
    assert not errors, errors
    print('PASS',engine,'single download, target selection, isolation, withdrawal, decline, manual copy, language')


if __name__ == '__main__':
    with sync_playwright() as pw:
        root = receiver.run
        for engine in ('edge','webkit'):
            receiver.run = root / engine
            with receiver.running():
                browser = (pw.chromium.launch(channel='msedge',args=['--no-proxy-server'])
                           if engine=='edge' else pw.webkit.launch())
                check(browser,engine)
                browser.close()
