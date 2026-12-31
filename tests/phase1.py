"""浏览器端功能与布局回归。使用独立回环接收端，不修改系统启动项。"""
import json, time
from playwright.sync_api import sync_playwright, expect
from integration import photo_batch
import receiver


def capture(page, name, mask=()):
    page.wait_for_timeout(550)
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"),name
    page.screenshot(path=str(receiver.root / (name+'.png')),full_page=True,scale='css',
                    mask=[page.locator(q) for q in mask],mask_color='#a1a1a6')


def pair(d,m,temporary=False):
    m.goto(receiver.mobile)
    expect(m.locator('#digits')).to_be_visible()
    m.fill('#digits',d.inner_text('#code').replace(' ',''))
    m.click('#codeBox button')
    expect(d.locator('#approve')).to_be_visible()
    assert d.inner_text('#pin')==m.inner_text('#check')!=''
    expect(d.locator('#trusted')).to_be_checked()
    if temporary:
        d.uncheck('#trusted')
    d.click('#approve')
    expect(m.locator('#work')).to_be_visible()
    expect(d.locator('#myDevices')).to_be_visible()


def icon(page,selector,name):
    b=page.locator(selector)
    expect(b).to_have_accessible_name(name)
    expect(b).to_have_text('')
    expect(b.locator('svg:visible')).to_have_count(1)
    assert b.evaluate('b=>b.offsetWidth>=44 && b.offsetHeight>=44'),selector
    return b


def mobile_dialog(page,trigger,panel):
    page.tap(trigger)
    expect(page.locator(panel+' h2')).to_be_focused()
    close=page.locator(panel+' .round')
    expect(close).to_have_css('outline-style','none')
    return close


def check(browser):
    d=browser.new_page(locale='zh-CN',viewport={'width':1100,'height':810},color_scheme='light')
    m=browser.new_page(locale='zh-CN',viewport={'width':390,'height':844},is_mobile=True,has_touch=True)
    other=browser.new_page(locale='zh-CN',is_mobile=True,has_touch=True)
    errors=[]
    for p in [d,m,other]:
        p.on('pageerror',lambda e:errors.append(str(e)))
        p.set_default_timeout(8000)
        p.on('dialog',lambda dlg:dlg.accept())
    d.goto(receiver.pc)
    expect(d.locator('#qr')).to_be_visible()
    capture(d,'welcome',['#qr','#code'])
    expect(d.locator('.intro h1')).to_have_css('cursor','default')
    expect(d.locator('#inbox')).to_have_css('cursor','pointer')
    expect(d.locator('#address')).to_be_hidden()
    pair(d,m)
    expect(m.locator('#firstSend')).to_be_visible()
    m.tap('#skipGuide')
    m.reload()
    expect(m.locator('#draft')).to_be_visible()
    expect(m.locator('#firstSend')).to_be_hidden()
    d.click('#deviceList button')
    icon(d,'#devicePanel form[method=dialog] button','关闭设备管理').click()
    expect(d.locator('#devicePanel')).to_be_hidden()
    d.click('#deviceList button')
    d.fill('#deviceName','随身手机')
    d.click('#deviceForm button')
    expect(d.locator('#deviceList')).to_contain_text('随身手机')
    d.click('#settings')
    expect(d.locator('#loginHint')).to_contain_text('自定义')
    capture(d,'preferences')
    d.click('#diagnose')
    expect(d.locator('#report')).to_contain_text('本机连接正常')
    expect(d.locator('#report')).to_contain_text('可用')
    capture(d,'diagnostic')
    d.keyboard.press('Escape')
    expect(d.locator('#preferences')).to_be_visible()
    d.route('**/api/update',lambda r:r.fulfill(json={'message':'测试新版本','available':True}))
    d.click('#update')
    expect(d.locator('#release')).to_have_attribute('href','https://github.com/Echogithu/AirSend/releases/latest')
    d.keyboard.press('Escape')
    d.unroute('**/api/update')
    print('PASS onboarding, skip persists, real diagnostic, simulated update available')
    expect(d.locator('#computerName')).to_have_css('cursor','text')
    expect(d.locator('#settingsTitle')).to_have_css('cursor','default')
    close=icon(d,'#preferences form[method=dialog] button','关闭接收设置')
    close.press('Enter')
    expect(d.locator('#preferences')).to_be_hidden()
    d.emulate_media(color_scheme='dark')
    d.click('#manage')
    close.hover()
    capture(d,'settings-dark')
    d.fill('#computerName','书房电脑')
    d.fill('#folder',str(receiver.run))
    d.click('#saveSettings')
    expect(m.locator('#host')).to_have_text('书房电脑')
    d.click('#addDevice')
    expect(d.locator('#code')).not_to_have_text('')
    back=icon(d,'#backDevices','返回我的设备')
    assert back.bounding_box()['x']<d.locator('#connectTitle').bounding_box()['x']
    capture(d,'pair-dark',['#qr','#code'])
    back.press('Enter')
    expect(d.locator('#myDevices')).to_be_visible()
    expect(d.locator('#addDevice')).to_be_focused()
    d.emulate_media(color_scheme='light')
    d.click('#addDevice')
    pair(d,other,temporary=True)
    expires=sorted(device['Expires'] for device in receiver.command('status')['devices'])
    assert len(expires)==2
    saved=json.loads((receiver.run/'devices.json').read_text())
    assert list(saved.values())==[expires[-1]]
    for expiry, hours in zip(expires,[8,90*24]):
        assert abs(expiry-time.time()-hours*3600)<120
    expect(d.locator('#deviceList button')).to_have_count(2)
    capture(d,'connected')
    d.locator('#deviceList button').filter(has_not_text='随身手机').click()
    d.click('#removeDevice')
    expect(other.locator('#digits')).to_be_visible()
    expect(m.locator('#work')).to_be_visible()
    expect(d.locator('#deviceList button')).to_have_count(1)
    print('PASS two paired browsers, rename, receiver settings, selective revoke')
    expect(m.locator('#draft')).to_have_attribute('placeholder','请输入')
    expect(m.locator('#draft')).to_have_css('cursor','text')
    icon(m,'#lock','锁定窗口')
    expect(m.locator('#lock .i-unlock')).to_be_visible()
    m.emulate_media(color_scheme='dark')
    m.route('**/api/send',lambda r:r.fulfill(json={'msg':'已请求粘贴'}))
    for n in range(6):
        m.fill('#draft','测试文字 '+str(n))
        m.click('#send')
        expect(m.locator('#draft')).to_have_value('')
    m.reload()
    mobile_dialog(m,'#info','#help')
    m.keyboard.press('Tab')
    expect(m.locator('#help .round')).to_be_focused()
    expect(m.locator('#help .round')).to_have_css('outline-style','solid')
    m.keyboard.press('Escape')
    expect(m.locator('#help')).to_be_hidden()
    mobile_dialog(m,'#historyBtn','#historyPanel')
    expect(m.locator('#recentText button')).to_have_count(5)
    capture(m,'history-dark')
    icon(m,'#historyPanel form[method=dialog] button','关闭最近发送').click()
    expect(m.locator('#historyPanel')).to_be_hidden()
    capture(m,'input-dark')
    m.click('#historyBtn')
    m.locator('#recentText button').nth(2).click()
    expect(m.locator('#draft')).to_have_value('测试文字 3')
    m.click('#historyBtn')
    m.click('#forget')
    expect(m.locator('#historyBtn')).to_be_hidden()
    print('PASS session-only recent five, restore, clear')
    pics=(photo_batch()*7)[:20]
    # 仅模拟粘贴回执，避免浏览器回归测试向用户窗口发送内容。
    m.route('**/api/image',lambda r:r.fulfill(json={'msg':'已请求粘贴'}))
    for count in (1,2):
        m.set_input_files('#photos',pics[:count])
        expect(m.locator('#pasteImage')).to_be_enabled()
        if count==1:
            icon(m,'#cancel','移除').click()
            expect(m.locator('#readyFile')).to_be_hidden()
            m.set_input_files('#photos',pics[:count])
        else:
            for key,name in [('earlier','前移'),('later','后移'),('zoom','放大'),('removePhoto','移除这张')]:
                icon(m,'#'+key,name)
            capture(m,'photos-dark')
        m.click('#pasteImage')
        expect(m.locator('#readyFile')).to_be_hidden()
        expect(m.locator('#strip button')).to_have_count(0)
        expect(m.locator('#copy')).to_be_enabled()
        expect(m.locator('#send')).to_be_enabled()
        if count==1:capture(m,'sent-dark')
        expect(m.locator('#draft')).to_have_value('测试文字 3')
    m.set_input_files('#photos',pics[:1])
    m.click('#pasteBoth')
    expect(m.locator('#readyFile')).to_be_hidden()
    expect(m.locator('#draft')).to_have_value('')
    m.fill('#draft','测试文字 3')
    m.unroute('**/api/image')
    m.emulate_media(color_scheme='light')
    print('PASS icon-only controls, keyboard, cursors, auto-clear single, multiple and captioned photos')
    m.set_input_files('#photos',pics[:10])
    expect(m.locator('#pasteBoth')).to_be_enabled()
    m.click('#zoom')
    expect(m.locator('#fullPhoto')).to_be_visible()
    m.click('#viewer button')
    m.locator('#strip button').first.drag_to(m.locator('#strip button').nth(1))
    assert m.locator('#strip img').first.get_attribute('alt')==pics[1]['name']
    m.set_input_files('#photos',pics[10:])
    expect(m.locator('#strip button')).to_have_count(20)
    expect(m.locator('#upload')).to_be_enabled()
    expect(m.locator('#pasteBoth')).to_be_hidden()
    expect(m.locator('#send')).to_have_text('只贴文字')
    capture(m,'twenty')
    m.click('#upload')
    expect(m.locator('#msg')).to_contain_text('已保存 20 张',timeout=15000)
    folder=receiver.run/'AirSend 收件夹'
    from collections import Counter
    assert Counter(f.read_bytes() for f in folder.iterdir())==Counter(f['buffer'] for f in pics)
    expect(m.locator('#draft')).to_have_value('测试文字 3')
    print('PASS 10 paste UI, drag, zoom, 20 originals saved')
    m.fill('#draft','')
    batch=[{'name':'资料 %d.txt'%i,'mimeType':'text/plain','buffer':('文件 %d'%i).encode()} for i in range(11)]
    m.set_input_files('#files',batch)
    expect(m.locator('#msg')).to_contain_text('10 个')
    m.set_input_files('#files',batch[:10])
    expect(m.locator('#queue button')).to_have_count(10)
    m.set_viewport_size({'width':320,'height':720})
    m.emulate_media(color_scheme='dark')
    capture(m,'queue')
    seen=[]
    def interrupt(route):
        seen.append(route.request.url)
        if len(seen)==3:route.fulfill(status=409,json={'error':'已暂停'})
        else:route.continue_()
    m.route('**/api/file?*',interrupt)
    m.click('#upload')
    expect(m.locator('#msg')).to_contain_text('已保存 2 个')
    expect(m.locator('#queue button')).to_have_count(8)
    expect(m.locator('#upload')).to_have_text('重试未完成项')
    m.click('#upload')
    expect(m.locator('#readyFile')).to_be_hidden()
    assert len(seen)==11 and seen[2]==seen[3]
    assert len(list(folder.glob('*.txt')))==10
    for f in batch[:10]:
        assert (folder/f['name']).read_bytes()==f['buffer']
    m.unroute('**/api/file?*')
    d.emulate_media(color_scheme='dark')
    expect(d.locator('#receipts')).to_contain_text('资料 9.txt')
    expect(d.locator('#receipts button')).to_have_count(3)
    expect(d.locator('#receipts button span:first-of-type')).to_have_text(['资料 9.txt','资料 8.txt','资料 7.txt'])
    capture(d,'received')
    d.click('#addDevice')
    expect(d.locator('#qr')).to_be_visible()
    capture(d,'recent-qr',['#name','#code','#qr','#deviceList'])
    d.click('#backDevices')
    assert not d.evaluate("document.querySelector('#last').getBoundingClientRect().bottom > document.querySelector('#manage').getBoundingClientRect().top")
    print('PASS 10 files, failed third, manual retry only unsaved files')
    # 在传输开始时通过用户可见的取消按钮中止，避免完成太快。
    m.set_input_files('#files',batch[:1])
    m.evaluate("""() => {
      const cancel=document.getElementById('stopUpload')
      new MutationObserver((_,observer)=>{
        if (!document.getElementById('progressBox').hidden) {observer.disconnect();cancel.click()}
      }).observe(document.getElementById('progressBox'),{attributes:true})
    }""")
    m.click('#upload')
    expect(m.locator('#ack')).to_be_visible()
    expect(m.locator('#msg')).to_contain_text('已取消')
    expect(m.locator('#upload')).to_be_disabled()
    m.click('#ack')
    m.click('#cancel')
    assert not errors,errors
    print('PASS cancel, ambiguous result requires confirmation')
    receiver.stop()
    expect(m.locator('#reconnect')).to_be_visible(timeout=10000)
    started=time.monotonic()
    receiver.start()
    expect(m.locator('#state')).to_have_text('已连接',timeout=3000)
    elapsed=time.monotonic()-started
    assert elapsed<3,elapsed
    print(f'PASS receiver reconnect {elapsed:.2f}s')
    expect(m.locator('#host')).to_have_text('书房电脑')
    expect(d.locator('#deviceList')).to_contain_text('随身手机')
    expect(other.locator('#digits')).to_be_visible()
    print('PASS restart, retained preferences, authorized browser only')


if __name__=='__main__':
    with receiver.running(), sync_playwright() as pw:
        browser=pw.chromium.launch(channel='msedge',headless=True,args=['--no-proxy-server'])
        check(browser)
        browser.close()
