"""Windows + Edge. Only operates on an isolated test receiver and test windows."""
import time, http.client, ssl, hashlib
from receiver import repo, root, run, pc, mobile, start, stop, running
import cv2,numpy as np
from playwright.sync_api import sync_playwright,expect
from desktop_test import editor as create_editor,w,focus as activate,activate_window
from queue import Queue,Empty
from threading import Thread
from concurrent.futures import Future
calls=Queue()
def gui():
    while True:
        w.PumpWaitingMessages()
        try:result,fn,args=calls.get(timeout=.005)
        except Empty:continue
        try:result.set_result(fn(*args))
        except Exception as ex:result.set_exception(ex)
def ui(fn,*args):
    f=Future()
    calls.put((f,fn,args))
    return f.result(timeout=6)
def editor():
    h=ui(create_editor)
    assert not ui(w.GetWindowText,h)
    return h
def focus(h):ui(activate,h)
def content(h):return ui(w.GetWindowText,h)
def close(h):ui(w.DestroyWindow,h)
def pump(ms=900):
    time.sleep(ms/1000)
def lock_editor(m,h):
    focus(h)
    assert w.GetForegroundWindow()==h
    with m.expect_response('**/api/lock') as event:
        m.click('#lock')
    response=event.value
    assert response.ok,(response.status,response.json().get('error'))
    expect(m.locator('#lock')).to_have_accessible_name('解除锁定')
def check_https_entry():
    for method,path,host,status in [
        ('GET','/','127.0.0.1:19765',302),
        ('HEAD','/','127.0.0.1:19765',302),
        ('GET','/?next=ignored','127.0.0.1:19765',302),
        ('GET','/','elsewhere.test',403),
        ('GET','/app.js','127.0.0.1:19765',403),
        ('POST','/api/pair','127.0.0.1:19765',403),
        ('POST','/api/send','127.0.0.1:19765',403),
        ('POST','/api/file','127.0.0.1:19765',403)]:
        conn=http.client.HTTPConnection('127.0.0.1',19765,timeout=4)
        try:
            conn.request(method,path,headers={'Host':host})
            res=conn.getresponse()
            body=res.read()
            assert res.status==status,(method,path,res.status,body[:100])
            assert res.getheader('Location')==(mobile.replace('http:', 'https:') if status==302 else None)
            assert res.getheader('Set-Cookie') is None
        finally:conn.close()
    print('PASS HTTP entry upgrade and plaintext API refusal')
def check_first_visit(d):
    # 先测试初次访问的真实信任状态，再用独立测试实例的证书验证地址及控制台指纹。
    conn=http.client.HTTPSConnection('127.0.0.1',19765,timeout=4,context=ssl.create_default_context())
    try:
        conn.connect()
    except ssl.SSLCertVerificationError as exc:
        assert exc.verify_code==18,exc.verify_message
        print('LAN default trust: self-signed certificate (manual verification needed)')
    else:raise AssertionError('unexpected implicit trust for fresh test certificate')
    finally:conn.close()
    cert=(run/'receiver.pem').read_text().split('-----END CERTIFICATE-----')[0]+'-----END CERTIFICATE-----'
    ctx=ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
    ctx.load_verify_locations(cadata=cert)
    conn=http.client.HTTPSConnection('127.0.0.1',19765,timeout=4,context=ctx)
    try:
        conn.connect()
        fp=hashlib.sha256(conn.sock.getpeercert(True)).hexdigest().upper()
    finally:conn.close()
    expect(d.locator('#verify summary')).to_be_visible()
    d.locator('#verify summary').click()
    expect(d.locator('#fingerprint')).to_be_visible()
    assert ''.join(d.inner_text('#fingerprint').split())==fp
    d.screenshot(path=str(root/'verify.png'),full_page=True)
    d.locator('#verify summary').click()
    print('PASS LAN certificate identity + full displayed fingerprint')
def check_http_entry():
    conn=http.client.HTTPConnection('127.0.0.1',19765,timeout=4)
    try:
        conn.request('GET','/')
        response=conn.getresponse()
        assert response.status==200 and not response.getheader('Location'),(response.status,response.getheader('Location'))
        assert b'id="draft"' in response.read()
        assert not (run/'receiver.pem').exists()
        conn.request('POST','/api/send','{}',{'Origin':mobile[:-1],'X-VoiceDrop':'1'})
        r=conn.getresponse()
        assert r.status==401
        r.read()
    finally:conn.close()
    print('PASS HTTP default, no redirect, no certificate, unpaired blocked')
def focus_edge(page,selector):
    # Edge 选中标签页时，Windows 可能仍把另一个程序留在前台。只激活本次测试的唯一窗口。
    title='AirSend-'+run.name
    page.evaluate('s=>document.title=s',title)
    page.bring_to_front()
    matches=[]
    for _ in range(30):
        w.EnumWindows(lambda h,_:matches.append(h) if w.IsWindowVisible(h) and w.GetWindowText(h).startswith(title) else None,None)
        if matches:break
        pump(50)
    assert len(matches)==1
    h=matches[0]
    activate_window(h)
    page.click(selector)
    assert w.GetForegroundWindow()==h and page.evaluate('document.hasFocus()')
def check_image(m,page):
    import win32clipboard as clip,pywintypes
    def formats():
        # 恢复通知可能让剪贴板监听器短暂持锁。只重试打开，仍逐项比较格式。
        for attempt in range(20):
            try:
                clip.OpenClipboard()
                break
            except pywintypes.error as e:
                if e.winerror!=5 or attempt==19:raise
                pump(15)
        try:
            ids=[]
            fmt=0
            while (fmt:=clip.EnumClipboardFormats(fmt)):ids.append(fmt)
            return sorted(ids)
        finally:clip.CloseClipboard()
    page.set_content("""<div contenteditable="plaintext-only" id="compose" style="min-height:60px;white-space:pre-wrap"></div><section></section>
    <script>
    window.enters=0
    window.received=[]
    document.addEventListener('keydown',e=>{if(e.key==='Enter')window.enters++})
    document.querySelector('#compose').addEventListener('paste',e=>{
        if(!e.isTrusted)return
        if(!e.clipboardData.files.length){
            received.push(e.clipboardData.getData('text/plain').replaceAll(String.fromCharCode(13),''))
            return
        }
        e.preventDefault()
        received.push('image')
        for(const file of e.clipboardData.files){
            const img=new Image()
            img.src=URL.createObjectURL(file)
            document.querySelector('section').appendChild(img)
        }
    })
    </script>""")
    focus_edge(page,'#compose')
    draft=m.input_value('#draft')
    assert draft
    m.click('#lock')
    expect(m.locator('#current')).to_contain_text('已锁定 · Microsoft Edge')
    pixels=np.full((91,181,3),(25,65,211),np.uint8)
    pixels[50:]=(211,120,33)
    for i,ext in enumerate(['png','jpeg']):
        data=cv2.imencode('.'+ext,pixels)[1].tobytes()
        if i==1:m.fill('#draft','')
        m.set_input_files('#photos',{'name':'手机照片.'+ext,'mimeType':'image/'+ext,'buffer':data})
        expect(m.locator('#preview')).to_be_visible()
        expect(m.locator('#pasteImage')).to_be_enabled()
        expect(m.locator('#draft')).to_be_visible()
        expect(m.locator('#draft')).to_be_editable()
        if i==1:
            expect(m.locator('#pasteBoth')).to_be_hidden()
            m.fill('#draft',draft)
        expect(m.locator('#draft')).to_have_value(draft)
        expect(m.locator('#pasteBoth')).to_be_visible()
        expect(m.locator('#pasteImage')).to_have_text('只贴图片')
        if i==0:
            for width in (320,390):
                m.set_viewport_size({'width':width,'height':740})
                assert m.evaluate('document.documentElement.scrollWidth <= innerWidth')
            m.screenshot(path=str(root/'compose-ready.png'))
            other=editor()
            try:
                m.click('#pasteBoth')
                expect(m.locator('#msg')).to_contain_text('窗口已切换')
                expect(m.locator('#draft')).to_have_value(draft)
                expect(m.locator('#preview')).to_be_visible()
                assert not content(other) and page.locator('section img').count()==0
            finally:close(other)
            focus_edge(page,'#compose')
            m.evaluate("document.dispatchEvent(new Event('visibilitychange'))")
            expect(m.locator('#current')).to_have_text('已锁定 · Microsoft Edge',timeout=6500)
        assert page.evaluate("document.hasFocus() && document.activeElement.id==='compose'")
        before=formats()
        with m.expect_response('**/api/image') as event:m.click('#pasteImage' if i==0 else '#pasteBoth')
        response=event.value
        assert response.ok,(response.status,response.json().get('error'))
        expect(m.locator('#msg')).to_contain_text('已请求粘贴')
        expect(m.locator('#pasteImage')).to_be_disabled()
        assert formats()==before,'clipboard formats changed'
        print('PASS clipboard restored',ext)
        expect(page.locator('section img')).to_have_count(i+1)
        img=page.locator('section img').nth(i)
        expect(img).to_have_js_property('naturalWidth',181)
        expect(img).to_have_js_property('naturalHeight',91)
        rgb=img.evaluate("""img=>{
            const c=document.createElement('canvas').getContext('2d')
            c.drawImage(img,0,0)
            return [10,80].map(y=>[...c.getImageData(15,y,1,1).data].slice(0,3))
        }""")
        assert np.max(np.abs(np.array(rgb)-[[211,65,25],[33,120,211]]))<=3,rgb
        assert not page.evaluate('enters') and not list((run/'Inbox').glob('*'))
        if i==0:
            assert page.evaluate('received')==['image']
        else:
            assert page.evaluate('received')==['image','image',draft]
            assert page.inner_text('#compose').replace('\r','')==draft
            expect(m.locator('#draft')).to_have_value('')
            m.click('#undo')
        expect(m.locator('#readyFile')).to_be_hidden()
        expect(m.locator('#draft')).to_have_value(draft)
        if i==0:
            m.click('#lock')
            expect(m.locator('#lock')).to_have_accessible_name('锁定窗口')
    m.set_input_files('#photos',repo/'web/icon.png')
    expect(m.locator('#pasteBoth')).to_be_enabled()
    assert page.evaluate("document.hasFocus() && document.activeElement.id==='compose'")
    m.click('#pasteBoth')
    expect(page.locator('section img')).to_have_count(3)
    other=editor()
    try:
        expect(m.locator('#ack')).to_be_visible()
        expect(m.locator('#msg')).to_contain_text('文字未贴')
        expect(m.locator('#draft')).to_have_value(draft)
        expect(m.locator('#preview')).to_be_visible()
        assert not content(other) and page.evaluate('received')==['image','image',draft,'image']
        m.click('#ack')
        m.click('#cancel')
    finally:close(other)
    print('PASS image-first and text-first, real image + multiline paste, focus loss between steps, draft recovery')
    m.set_input_files('#photos',{'name':'bad.png','mimeType':'image/png','buffer':b'bad'})
    expect(m.locator('#msg')).to_contain_text('无法预览')
    expect(m.locator('#pasteImage')).to_be_hidden()
    expect(m.locator('#upload')).to_be_enabled()
    m.click('#cancel')
    check_batch_paste(m,page)
    print('PASS Edge PNG/JPEG attachments, RGB, dimensions, switch guard, no Enter, draft and save fallback')
def photo_batch():
    files=[]
    for i,colour in enumerate(((18,180,223),(244,82,30),(34,147,89))):
        img=np.full((100,144+i,3),colour,np.uint8)
        cv2.circle(img,(72,49),28,(240,241,240),-1)
        cv2.putText(img,str(i+1),(60,63),cv2.FONT_HERSHEY_SIMPLEX,1.15,(37,70,45),2)
        ext='jpeg' if i==1 else 'png'
        files.append({'name':'photo%d.'%i+ext,'mimeType':'image/'+ext,'buffer':cv2.imencode('.'+ext,img)[1].tobytes()})
    return files

def arrange(m):
    files=photo_batch()
    m.set_input_files('#photos',files[:2])
    expect(m.locator('#gallery')).to_be_visible()
    m.set_input_files('#photos',files[2:])
    expect(m.locator('#strip button')).to_have_count(3)
    expect(m.locator('#upload')).to_be_enabled()
    m.locator('#strip button').nth(1).click()
    m.click('#earlier')
    assert m.locator('#strip img').first.get_attribute('alt')==files[1]['name']
    m.locator('#strip button').last.click()
    m.click('#removePhoto')
    expect(m.locator('#strip button')).to_have_count(2)
    expect(m.locator('#upload')).to_be_enabled()
    return [files[1],files[0]]

def check_batch_ui(m, inbox):
    draft=m.input_value('#draft')
    expect(m.locator('#device')).not_to_have_text('')
    wanted=arrange(m)
    m.fill('#draft','两张截图，帮我看看哪里不一样。')
    for width,height in [(375,380),(320,360)]:
        m.set_viewport_size({'width':width,'height':height})
        m.focus('#draft')
        m.wait_for_function("""() => {
            const area=document.querySelector('#draft').getBoundingClientRect()
            const paste=document.querySelector('#pasteBoth').getBoundingClientRect()
            return area.top>=0 && paste.height>0 && paste.bottom<=innerHeight
        }""",timeout=3000)
        expect(m.locator('#work .primary:visible')).to_have_count(1)
    m.evaluate('window.scrollTo(0,0)')
    for w in (320,390):
        m.set_viewport_size({'width':w,'height':760})
        assert m.evaluate('document.documentElement.scrollWidth<=innerWidth')
        save=m.locator('#upload').bounding_box()
        clear=m.locator('#clearPhotos').bounding_box()
        assert clear['x']-save['x']-save['width']>=16
        expect(m.locator('#clearPhotos')).to_have_accessible_name('清空图片')
        m.screenshot(path=str(root/('daily-%d.png'%w)))
    m.set_input_files('#photos',photo_batch()*7)
    expect(m.locator('#msg')).to_contain_text('最多 20 张')
    expect(m.locator('#strip button')).to_have_count(2)
    m.context.set_offline(True)
    expect(m.locator('#state')).to_have_text('正在重连…',timeout=9000)
    expect(m.locator('#upload')).to_be_disabled()
    m.context.set_offline(False)
    expect(m.locator('#state')).to_have_text('已连接',timeout=9000)
    expect(m.locator('#strip button')).to_have_count(2)
    m.click('#upload')
    expect(m.locator('#msg')).to_contain_text('已保存 2 张')
    for f in wanted:assert (inbox/f['name']).read_bytes()==f['buffer']
    expect(m.locator('#draft')).to_have_value('两张截图，帮我看看哪里不一样。')
    m.fill('#draft','')
    m.set_input_files('#files',{'name':'文档.txt','mimeType':'text/plain','buffer':b'example'})
    expect(m.locator('#saveFile #upload')).to_be_visible()
    expect(m.locator('#textActions')).to_be_hidden()
    m.fill('#draft','独立发送')
    expect(m.locator('#fileMeta #upload')).to_be_visible()
    expect(m.locator('#send')).to_be_visible()
    m.click('#cancel')
    m.fill('#draft',draft)
    print('PASS batch UI append / reorder / remove / limit / offline recovery / two original files')

def check_batch_paste(m,page):
    draft=m.input_value('#draft')
    focus_edge(page,'#compose')
    expect(m.locator('#current')).to_contain_text('Microsoft Edge',timeout=6000)
    m.click('#lock')
    expect(m.locator('#current')).to_have_text('已锁定 · Microsoft Edge')
    arrange(m)
    text='两张图片🌿\n先蓝后黄'
    m.fill('#draft',text)
    before=page.locator('section img').count()
    assert page.evaluate("document.hasFocus() && document.activeElement.id==='compose'")
    with m.expect_response('**/api/image',timeout=11000) as event:m.click('#pasteBoth')
    response=event.value
    assert response.ok,(response.status,response.json().get('error'))
    expect(m.locator('#msg')).to_contain_text('2 张图片和文字')
    expect(page.locator('section img')).to_have_count(before+2)
    assert page.evaluate('received.slice(-3)')==['image','image',text]
    for i,wanted in enumerate([145,144]):
        expect(page.locator('section img').nth(before+i)).to_have_js_property('naturalWidth',wanted)
    assert not page.evaluate('enters')
    expect(m.locator('#draft')).to_have_value('')
    expect(m.locator('#readyFile')).to_be_hidden()
    expect(m.locator('#strip button')).to_have_count(0)
    # 两次追加十张，每张约 7 MiB，覆盖旧的 64 MiB 批次上限。
    rng=np.random.default_rng(91)
    blobs=[cv2.imencode('.png',rng.integers(0,256,(1536,1536+i,3),dtype=np.uint8))[1].tobytes() for i in range(10)]
    total=sum(map(len,blobs))
    assert total>64*1024*1024
    for i in (0,5):
        m.set_input_files('#photos',[{'name':str(i+j)+'.png','mimeType':'image/png','buffer':blobs[i+j]} for j in range(5)])
        expect(m.locator('#upload')).to_be_enabled(timeout=20000)
    expect(m.locator('#strip button')).to_have_count(10)
    m.fill('#draft','十张图的说明')
    with m.expect_response('**/api/image',timeout=85000) as event:m.click('#pasteBoth')
    assert event.value.ok,event.value.status
    expect(page.locator('section img')).to_have_count(before+12)
    assert page.evaluate('received.slice(-11)')==['image']*10+['十张图的说明']
    assert not page.evaluate('enters')
    for i in range(10):
        expect(page.locator('section img').nth(before+2+i)).to_have_js_property('naturalWidth',1536+i)
    print('PASS 10 real images in order + caption, %d PNG bytes, no Enter'%total)
    expect(m.locator('#readyFile')).to_be_hidden()
    expect(m.locator('#strip button')).to_have_count(0)
    m.fill('#draft',draft)
    m.click('#lock')
    expect(m.locator('#lock')).to_have_accessible_name('锁定窗口')
    print('PASS real ordered 2 images then multiline caption, no Enter')

def check_theme(page):
    expect(page).to_have_title('轻送 · AirSend')
    expect(page.locator('.brand img')).to_have_js_property('naturalWidth',192)
    picker=page.locator('#theme')
    def verify(mode,actual):
        expect(page.locator('#themeMenu [aria-checked=true]')).to_have_attribute('value',mode)
        expect(picker).to_have_attribute('aria-expanded','false')
        expect(page.locator('html')).to_have_attribute('data-theme',actual)
        bg='#101012' if actual=='dark' else '#f5f5f7'
        expect(page.locator('meta[name="theme-color"]')).to_have_attribute('content',bg)
    def select(mode):
        picker.click()
        expect(picker).to_have_attribute('aria-expanded','true')
        page.locator(f'#themeMenu button[value="{mode}"]').click()
        expect(picker).to_be_focused()
    page.emulate_media(color_scheme='dark')
    verify('system','dark')
    picker.press('ArrowDown')
    page.keyboard.press('End')
    expect(page.locator('#themeMenu [value=dark]')).to_be_focused()
    page.keyboard.press('Escape')
    expect(picker).to_be_focused()
    verify('system','dark')
    select('light')
    page.reload()
    verify('light','light')
    select('dark')
    page.emulate_media(color_scheme='light')
    page.reload()
    verify('dark','dark')
    select('system')
    verify('system','light')
    page.emulate_media(color_scheme='dark')
    verify('system','dark')
    print('PASS AirSend theme: system changes, dark and light overrides, reload')

def check_feedback(context):
    # 独立页面拦截发送，不向当前桌面输入测试文字。
    m=context.new_page()
    try:
        m.set_default_timeout(6000)
        m.set_viewport_size({'width':320,'height':360})
        m.route('**/api/send',lambda r:r.fulfill(json={'msg':'已请求粘贴'}))
        m.goto(mobile)
        m.fill('#draft','检查提示')
        m.click('#send')
        expect(m.locator('#msg')).to_contain_text('已请求粘贴')
        # 页面禁用 eval，在测试端轮询实际位置，保留亚像素取整容差。
        deadline=time.monotonic()+2.8
        while not m.locator('#msg').evaluate("el=>el.textContent && el.getBoundingClientRect().bottom<=innerHeight+1"):
            assert time.monotonic()<deadline,'回执未在消失前滚入视口'
            m.wait_for_timeout(50)
        expect(m.locator('#msg')).to_be_empty(timeout=3500)
        m.click('#undo')
        expect(m.locator('#draft')).to_have_value('检查提示')
        m.click('#send')
        expect(m.locator('#msg')).to_contain_text('已请求粘贴')
        m.fill('#draft','下一段')
        expect(m.locator('#msg')).to_be_empty()
        m.unroute('**/api/send')
        m.route('**/api/send',lambda r:r.fulfill(status=409,json={'error':'窗口已切换'}))
        m.click('#send')
        expect(m.locator('#msg')).to_contain_text('窗口已切换')
        m.wait_for_timeout(3100)
        expect(m.locator('#msg')).to_contain_text('窗口已切换')
        expect(m.locator('#draft')).to_have_value('下一段')
        print('PASS feedback visible on short screen, timeout, edit and persistent error')
    finally:
        m.close()

def check(pw,headless_only=False):
    check_http_entry()
    Thread(target=gui,daemon=True).start()
    browser=pw.chromium.launch(channel='msedge',headless=True,args=['--no-proxy-server'])
    d=browser.new_page(locale='zh-CN',viewport={'width':1100,'height':790})
    c=browser.new_context(locale='zh-CN',is_mobile=True,has_touch=True,viewport={'width':390,'height':844})
    m=c.new_page()
    errors=[]
    for page in [m,d]:
        page.on('pageerror',lambda e:errors.append(str(e)))
        page.set_default_timeout(6200)
    d.goto(pc)
    check_theme(d)
    d.wait_for_selector('#qr[src]')
    expect(d.locator('#verify')).to_be_hidden()
    expect(d.locator('#lanNotice')).to_be_visible()
    assert d.locator('#qr').evaluate('e=>e.naturalWidth')>0
    d.screenshot(path=str(root/'desk.png'))
    image=cv2.imdecode(np.frombuffer(d.locator('#qr').screenshot(),np.uint8),cv2.IMREAD_GRAYSCALE)
    url=cv2.QRCodeDetector().detectAndDecode(image)[0]
    assert url.startswith(mobile+'#') and url.endswith(d.inner_text('#code').replace(' ',''))
    m.goto(mobile.replace('https://','http://'))
    check_theme(m)
    m.wait_for_selector('#digits')
    assert m.url==mobile
    m.goto('about:blank')
    m.goto(url)
    d.wait_for_selector('#approve')
    assert d.inner_text('#pin')==m.inner_text('#check')!=''
    d.click('#approve')
    m.wait_for_selector('#draft')
    assert m.url==mobile
    cookie=next(v for v in c.cookies(mobile+'api/status') if v['name']=='voicedrop-lan')
    assert cookie['httpOnly'] and not cookie['secure'] and cookie['sameSite']=='Strict'
    print('PASS HTTP QR decoded + desktop approval + LAN cookie')
    # 二次扫码复用当前标签页，URL 只有配对码片段改变。
    other_phone=browser.new_page(locale='zh-CN')
    other_phone.goto(mobile)
    other_phone.wait_for_selector('#digits')
    expect(d.locator('#approve')).to_be_hidden()
    d.click('#addDevice')
    d.wait_for_selector('#qr[src]')
    other_phone.goto(mobile+'#'+d.inner_text('#code').replace(' ',''))
    d.wait_for_selector('#approve')
    expect(other_phone.locator('#check')).to_have_text(d.inner_text('#pin'))
    assert other_phone.url==mobile
    d.click('#deny')
    expect(d.locator('#approve')).to_be_hidden()
    other_phone.close()
    print('PASS same-tab QR and rejection')
    check_feedback(c)
    m.screenshot(path=str(root/'phone.png'))
    for width in (320,375,428):
        m.set_viewport_size({'width':width,'height':740})
        assert m.evaluate('document.documentElement.scrollWidth <= innerWidth')
    m.set_viewport_size({'width':390,'height':844})
    m.fill('#draft','修改后的 Voice 123\n第二行 🌿')
    m.reload()
    expect(m.locator('#draft')).to_have_value('修改后的 Voice 123\n第二行 🌿')
    c.set_offline(True)
    expect(m.locator('#state')).to_have_text('正在重连…')
    assert m.is_disabled('#send')
    c.set_offline(False)
    expect(m.locator('#state')).to_have_text('已连接')
    print('PASS width + reload + reconnect')
    if headless_only:
        assert not errors,errors
        browser.close()
        return
    import win32api
    for _ in range(1200):
        if win32api.GetTickCount()-win32api.GetLastInputInfo()>10000:break
        pump(250)
    else:raise RuntimeError('桌面使用中，未启动粘贴测试')
    edge=pw.chromium.launch(channel='msedge',headless=False,args=['--window-size=720,480','--window-position=50,50'])
    try:check_image(m,edge.new_page())
    finally:edge.close()
    check_batch_ui(m,run/'Inbox')
    h=editor()
    try:
        lock_editor(m,h)
        other=editor()
        try:
            m.click('#send')
            expect(m.locator('#msg')).to_contain_text('不在前台')
            assert not content(h) and not content(other),(len(content(h)),len(content(other)))
        finally:close(other)
        focus(h)
        m.evaluate("document.dispatchEvent(new Event('visibilitychange'))")
        expect(m.locator('#current')).not_to_contain_text('已切走')
        m.click('#send')
        pump()
        expect(m.locator('#msg')).to_contain_text('已请求粘贴')
        assert content(h).replace('\r\n','\n')=='修改后的 Voice 123\n第二行 🌿'
        assert m.input_value('#draft')==''
        m.click('#undo')
        m.click('#lock')
        expect(m.locator('#lock')).to_have_accessible_name('锁定窗口')
        m.fill('#draft','末尾')
        focus(h)
        assert w.GetForegroundWindow()==h
        m.click('#send')
        pump()
        expect(m.locator('#msg')).to_contain_text('已请求粘贴')
        assert content(h)=='修改后的 Voice 123\r\n第二行 🌿末尾',(len(content(h)),content(h).count('末尾'),w.GetForegroundWindow()==h,m.inner_text('#msg'),m.input_value('#draft'))
        expected=content(h)
        for i in range(100):
            line=f'【追加 {i}】'
            m.fill('#draft',line)
            focus(h)
            assert w.GetForegroundWindow()==h
            m.click('#send')
            pump(610)
            expect(m.locator('#msg')).to_contain_text('已请求粘贴')
            expected+=line
            assert content(h)==expected,(i,len(content(h)),len(expected),w.GetForegroundWindow()==h)
        print('PASS phone → lock / switched window / multiline / undo / follow → native edit + 100 appends')
    finally:close(h)
    edge=pw.chromium.launch(channel='msedge',headless=False,args=['--window-size=720,480','--window-position=50,50'])
    try:
        page=edge.new_page()
        page.set_content('<form><textarea id="box"></textarea><button>submit</button></form>')
        focus_edge(page,'#box')
        expect(m.locator('#current')).to_contain_text('Microsoft Edge',timeout=6000)
        m.fill('#draft','Edge 输入框\n中文 mixed 🌎')
        assert page.evaluate("document.hasFocus() && document.activeElement.id === 'box'")
        m.click('#send')
        expect(m.locator('#msg')).to_contain_text('已请求粘贴')
        expect(page.locator('#box')).to_have_value('Edge 输入框\n中文 mixed 🌎')
        print('PASS headed Edge textarea')
        m.fill('#draft','丢回执')
        def lost(route):
            response=route.fetch()
            assert response.ok
            route.abort()
        m.route('**/api/send',lost,times=1)
        assert page.evaluate("document.hasFocus() && document.activeElement.id === 'box'")
        m.click('#send')
        expect(m.locator('#ack')).to_be_visible()
        assert m.is_disabled('#send')
        assert m.input_value('#draft')=='丢回执'
        assert page.input_value('#box').count('丢回执')==1
        m.reload()
        expect(m.locator('#ack')).to_be_visible()
        m.click('#ack')
        assert page.input_value('#box').count('丢回执')==1
        print('PASS dropped acknowledgement: no resend, draft kept')
    finally:edge.close()
    for i,name in enumerate(['icon.png','icon (1).png']):
        m.set_input_files('#photos',repo/'web/icon.png')
        m.click('#upload')
        expect(m.locator('#msg')).to_contain_text(name)
        assert (run/'Inbox'/name).read_bytes()==(repo/'web/icon.png').read_bytes()
    m.set_input_files('#files',{'name':'文档.txt','mimeType':'text/plain','buffer':b'payload'})
    m.click('#upload')
    expect(m.locator('#msg')).to_contain_text('文档.txt')
    assert (run/'Inbox'/'文档.txt').read_bytes()==b'payload'
    print('PASS image + same name + file')
    m.fill('#draft','测试不自动重发')
    d.click('#pause')
    expect(m.locator('#state')).to_contain_text('暂停')
    assert m.is_disabled('#send')
    d.click('#pause')
    expect(m.locator('#state')).to_have_text('已连接')
    h=editor()
    try:
        lock_editor(m,h)
    finally:close(h)
    stop()
    expect(m.locator('#state')).to_have_text('正在重连…')
    start()
    expect(m.locator('#state')).to_have_text('已连接',timeout=10000)
    assert m.input_value('#draft')=='测试不自动重发'
    assert m.is_disabled('#send')
    m.click('#acceptMode')
    expect(m.locator('#send')).to_be_enabled()
    print('PASS lost lock requires explicit choice')
    d.reload()
    d.on('dialog',lambda dialog:dialog.accept())
    d.click('#settings')
    d.click('#revoke')
    m.wait_for_selector('#digits')
    m.fill('#digits',d.inner_text('#code').replace(' ',''))
    m.click('#codeBox button')
    d.wait_for_selector('#approve')
    d.click('#approve')
    m.wait_for_selector('#draft')
    print('PASS pause + restart + revoke + manual pair')
    assert not errors,errors
    browser.close()
if __name__=='__main__':
    import argparse
    parser=argparse.ArgumentParser()
    parser.add_argument('--headless-only',action='store_true',help='只运行无需控制前台窗口和剪贴板的浏览器测试')
    options=parser.parse_args()
    with running(), sync_playwright() as pw:
        check(pw,options.headless_only)
    with running(https=True):
        check_https_entry()
        with sync_playwright() as pw:
            browser=pw.chromium.launch(channel='msedge',headless=True,args=['--no-proxy-server'])
            page=browser.new_page(locale='zh-CN')
            page.goto(pc)
            page.wait_for_selector('#qr[src]',timeout=5000)
            check_first_visit(page)
            page.click('#fallback summary')
            expect(page.locator('#address')).to_be_visible()
            assert page.inner_text('#address')==mobile.replace('http:','https:')
            browser.close()
