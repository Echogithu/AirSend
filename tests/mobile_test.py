"""用 Windows 版 Playwright WebKit 验证选图回到网页后的交互，不控制系统相册。"""
from playwright.sync_api import expect, sync_playwright

from integration import photo_batch
import receiver
from phase1 import capture, mobile_dialog, pair


def pick(page, files):
    with page.expect_file_chooser() as opened:
        page.tap('#image')
    chooser=opened.value
    assert chooser.is_multiple()
    chooser.set_files(files)
    expect(page.locator('#readyFile')).to_have_attribute('aria-busy','false')


def check(pw):
    browser=pw.webkit.launch(headless=True)
    d=browser.new_page(locale='zh-CN')
    d.goto(receiver.pc)
    expect(d.locator('#qr')).to_be_visible()
    m=browser.new_page(**{**pw.devices['iPhone 13'],'locale':'zh-CN'},color_scheme='dark')
    errors=[]
    m.on('pageerror',lambda err:errors.append(str(err)))
    m.set_default_timeout(6500)
    pair(d,m)
    m.evaluate("sessionStorage.setItem('recentText', JSON.stringify(['测试一下']))")
    m.reload()
    expect(m.locator('#work')).to_be_visible()
    expect(m.locator('#device')).to_have_text(m.inner_text('#host'))
    for mode in ('dark','light'):
        m.emulate_media(color_scheme=mode)
        capture(m,'wk-home-'+mode)
        for trigger,panel in [('#info','#help'),('#historyBtn','#historyPanel')]:
            close=mobile_dialog(m,trigger,panel)
            capture(m,'wk-'+panel[1:]+'-'+mode)
            close.tap()
            expect(m.locator(panel)).to_be_hidden()
    print('PASS WebKit iPhone 13 viewport, help + history focus, close, light and dark')
    m.fill('#draft','图片说明')
    m.evaluate("""() => {
        const create=URL.createObjectURL.bind(URL)
        window.reads=[]
        URL.createObjectURL=file=>{
            if(file instanceof File)reads.push(file.name)
            return create(file)
        }
    }""")
    pics=photo_batch()
    pick(m,pics[:1])
    expect(m.locator('#preview')).to_be_visible()
    pick(m,pics[1:])
    expect(m.locator('#strip img')).to_have_count(3)
    expect(m.locator('#pasteBoth')).to_be_visible()
    m.tap('#removePhoto')
    expect(m.locator('#strip img')).to_have_count(2)
    expect(m.locator('#readyFile')).to_have_attribute('aria-busy','false')
    assert m.evaluate('window.reads')==[f['name'] for f in pics]
    m.tap('#clearPhotos')
    expect(m.locator('#readyFile')).to_be_hidden()
    # 模拟浏览器已交付剪贴板图片，不使用系统剪贴板。
    m.evaluate("""async () => {
        const png=await (await fetch('/icon.png')).blob()
        const data=new DataTransfer()
        data.items.add(new File([png], '截图.png', {type:'image/png'}))
        const event=new Event('paste',{bubbles:true,cancelable:true})
        Object.defineProperty(event,'clipboardData',{value:data})
        document.querySelector('#draft').dispatchEvent(event)
    }""")
    expect(m.locator('#preview')).to_be_visible()
    expect(m.locator('#draft')).to_have_value('图片说明')
    assert not errors,errors
    print('PASS photo chooser callback, append/remove, three originals read once each, paste event + draft')
    browser.close()


if __name__=='__main__':
    with receiver.running(), sync_playwright() as pw:
        check(pw)
