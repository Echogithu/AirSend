"""在指定的可信局域网地址上验证独立实例，使用独立数据和 19781、19782 端口。"""
import sys,ipaddress
if len(sys.argv)!=2:raise SystemExit("用法: python -B daily_lan_test.py 本机IPv4地址/前缀长度")
lan=ipaddress.IPv4Interface(sys.argv[1])
if not lan.ip.is_private or lan.ip.is_loopback:raise SystemExit("仅使用可信的局域网 IPv4")
import time,subprocess,urllib.request,json,pathlib,uuid,socket,cv2,numpy as np
from playwright.sync_api import sync_playwright,expect
from receiver import exe, root
base='http://127.0.0.1:19782'
local=f'http://{lan.ip}:19781/'
named='http://'+socket.gethostname().lower()+'.local:19781/'
import integration as it
client=urllib.request.build_opener(urllib.request.ProxyHandler({}))
def launch(*args):
    with socket.socket() as probe:probe.bind(('127.0.0.1',19782))
    proc=subprocess.Popen([exe,'-port','19781','-local','19782','-data',str(root/uuid.uuid4().hex),'-quiet',*args],creationflags=subprocess.CREATE_NO_WINDOW)
    for i in range(40):
        try:
            status()
            assert proc.poll() is None
            return proc
        except OSError:time.sleep(.12)
    raise RuntimeError('control not ready')
def status(action='status',**fields):
    req=urllib.request.Request(base+'/api/'+action,json.dumps(fields).encode(),headers={'Origin':base,'X-VoiceDrop':'1'})
    with client.open(req,timeout=2) as r:return json.load(r)
def quit_app(proc):
    assert status('exit')['ok']
    assert proc.wait(timeout=7)==0
p=launch('-ip',str(lan.ip),'-home','10.255.255.252/30' if not str(lan.ip).startswith('10.') else '192.168.254.248/30')
try:
    assert not status()['valid']
    time.sleep(3.5)
    assert not status()['valid']
    print('PASS start when configured network missing: control stays open, LAN offline')
finally:quit_app(p)
with socket.socket() as blocked:
    blocked.bind((str(lan.ip),19781))
    blocked.listen(1)
    p=launch('-ip',str(lan.ip),'-home',str(lan.network))
    try:
        assert not status()['valid']
        initial=status()
        assert initial['networkState']=='port',initial['networkState']
        with sync_playwright() as pw:
            browser=pw.chromium.launch(channel='msedge',headless=True,args=['--no-proxy-server'])
            gate=browser.new_page(locale='zh-CN',viewport={'width':1080,'height':780})
            gate.goto(base)
            expect(gate.locator('#trustNetwork')).to_have_count(0)
            expect(gate.locator('#qr')).to_be_hidden()
            expect(gate.locator('#pause')).to_be_disabled()
            gate.screenshot(path=str(root/'busy-port.png'),mask=[gate.locator('#name')],mask_color='#86868b')
            expect(gate.locator('#connectTitle')).to_contain_text('端口')
            browser.close()
        time.sleep(1.2)
        assert status()['networkState']=='port'
        blocked.close()
        for i in range(15):
            time.sleep(.45)
            if status()['valid']:break
        s=status()
        assert s['valid'] and s['url']==local and 'http://'+s['alias']+'/'==named
        print('PASS busy port recovered automatically without receiver restart')
        with sync_playwright() as pw:
            browser=pw.chromium.launch(channel='msedge',headless=True,args=['--no-proxy-server'])
            d=browser.new_page(locale='zh-CN',viewport={'width':1080,'height':810})
            d.goto(base)
            d.set_default_timeout(6200)
            def verify_qr(address):
                expect(d.locator('#address')).to_have_text(address)
                expect(d.locator('.intro h1')).to_have_text('从手机发到电脑')
                expect(d.locator('.connect .network')).to_be_in_viewport()
                expect(d.locator('.connect .network')).to_contain_text('同一个网络')
                d.wait_for_selector('#qr[src]')
                png=cv2.imdecode(np.frombuffer(d.locator('#qr').screenshot(),np.uint8),cv2.IMREAD_GRAYSCALE)
                assert cv2.QRCodeDetector().detectAndDecode(png)[0]==address+'#'+d.inner_text('#code').replace(' ','')
            verify_qr(local)
            d.screenshot(path=str(root/'daily-desk.png'),mask=[d.locator('#qr'),d.locator('#code')])
            expect(d.locator('#address')).to_be_hidden()
            qr_top=d.locator('#qr').bounding_box()['y']
            d.click('#fallback summary')
            expect(d.locator('#address')).to_be_visible()
            assert d.locator('#qr').bounding_box()['y']==qr_top
            for selector, expected in [('#fixed',named),('#direct',local),('#fixed',named)]:
                d.click(selector)
                verify_qr(expected)
            m=browser.new_page(locale='zh-CN',is_mobile=True,has_touch=True,viewport={'width':390,'height':844})
            m.set_default_timeout(9500)
            m.goto(named,timeout=14000)
            expect(m.locator('#phoneNetwork')).to_be_visible()
            m.fill('#digits',d.inner_text('#code').replace(' ',''))
            m.click('#codeBox button')
            d.wait_for_selector('#approve')
            assert d.inner_text('#pin')==m.inner_text('#check')!=''
            expect(d.locator('#trustNetwork')).to_have_count(0)
            expect(d.locator('#profileName')).to_have_text(s['networkName'])
            assert d.is_checked('#trusted')==s['rememberDefault']
            d.uncheck('#trusted')
            d.screenshot(path=str(root/'beta4-pair.png'),full_page=True,mask=[d.locator(q) for q in ['#qr','#code','#pin','#name','#profileName']],mask_color='#86868b')
            d.click('#approve')
            expect(m.locator('#draft')).to_be_visible()
            expect(m.locator('#draft')).to_have_attribute('placeholder','请输入')
            expect(m.locator('#draft')).to_have_accessible_name('要发到电脑的文字')
            expect(m.locator('#host')).not_to_have_text('')
            expect(m.locator('#device')).to_have_text(m.inner_text('#host'))
            expect(m.locator('#work')).not_to_contain_text('固定入口')
            assert not m.evaluate('window.isSecureContext')
            expect(m.locator('#pasteLocal')).to_have_count(0)
            expect(m.locator('#attach button:visible')).to_have_text(['照片','文件'])
            m.tap('#draft')
            expect(m.locator('#draft')).to_be_focused()
            expect(m.locator('#draft')).to_have_attribute('placeholder','请输入')
            it.check_batch_ui(m,pathlib.Path(s['inbox']))
            expect(d.locator('#last')).to_contain_text('已收到')
            expect(d.locator('#last')).to_be_empty(timeout=4200)
            assert status()['last']==''
            d.reload()
            expect(d.locator('#myDevices')).to_be_visible()
            expect(d.locator('#qr')).to_be_hidden()
            d.click('#addDevice')
            d.wait_for_selector('#qr[src]')
            expect(d.locator('#last')).to_be_empty()
            print('PASS network guidance on both entries, draft prompt and expiring desktop receipt')
            m.set_input_files('#photos',it.photo_batch()*2)
            expect(m.locator('#strip button')).to_have_count(6)
            expect(m.locator('#upload')).to_be_enabled()
            m.fill('#draft','保留我的六张图片')
            packets=[]
            def fail_response(route):
                r=route.request
                sizes=[int(v) for v in r.headers['x-image-bytes'].split(',')]
                count=int(r.headers['x-text-bytes'])
                assert r.post_data_buffer[:count].decode()=='保留我的六张图片'
                assert len(sizes)==6 and sum(sizes)+count==len(r.post_data_buffer)
                for size in sizes:
                    chunk=r.post_data_buffer[count:count+size]
                    assert chunk==it.photo_batch()[len(packets)%3]['buffer']
                    packets.append(cv2.imdecode(np.frombuffer(chunk,np.uint8),cv2.IMREAD_COLOR).shape[1])
                    count+=size
                route.abort()
            m.route('**/api/image',fail_response)
            m.click('#pasteBoth')
            expect(m.locator('#ack')).to_be_visible()
            m.wait_for_timeout(2100)
            assert packets==[144,145,146]*2
            assert m.input_value('#draft')=='保留我的六张图片' and m.locator('#strip button').count()==6
            assert m.is_disabled('#pasteBoth')
            m.click('#ack')
            m.click('#clearPhotos')
            m.set_input_files('#photos',it.photo_batch())
            order=[]
            def partial(route):
                order.append(1)
                if len(order)==1:route.continue_()
                else:route.fulfill(status=409,json={'error':'测试暂停'})
            m.route('**/api/file?*',partial)
            m.click('#upload')
            expect(m.locator('#msg')).to_contain_text('已保存 1 张')
            expect(m.locator('#strip button')).to_have_count(2)
            assert m.locator('#strip img').first.get_attribute('alt')=='photo1.jpeg'
            print('PASS 6 original PNG/JPEG payloads in order, aborted request not replayed, partial original save')
            m.reload()
            expect(m.locator('#draft')).to_be_visible()
            m.goto(local)
            expect(m.locator('#digits')).to_be_visible()
            print('PASS both actual LAN QR codes and .local pairing, reload and separate IP origin')
            browser.close()
    finally:quit_app(p)
