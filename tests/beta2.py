"""中英文、手动粘贴和复制意图。拦截写入，避免更改用户剪贴板。"""
import base64
import re
from playwright.sync_api import sync_playwright, expect
from phase1 import capture, pair
from integration import photo_batch
import receiver


def language(page, mode):
    page.click('#language')
    page.click('#languageMenu button[value='+mode+']')
    expect(page.locator('html')).to_have_attribute('lang','zh-CN' if mode=='zh' else 'en')


def check(browser, engine):
    d=browser.new_page(locale='en-US',viewport={'width':1100,'height':810})
    m=browser.new_page(locale='en-US',viewport={'width':390,'height':844},
                       is_mobile=True,has_touch=True,color_scheme='dark')
    errors=[]
    for page in [d,m]:
        page.on('pageerror',lambda e:errors.append(str(e)))
        page.set_default_timeout(6500)
    d.goto(receiver.pc+'#pair')
    expect(d.locator('#qr')).to_be_visible()
    expect(d.locator('html')).to_have_attribute('lang','en')
    capture(d,'clipboard-'+engine+'-pc',['#qr','#code','#name'])
    expect(d.locator('#network')).to_contain_text('camera or WeChat')
    language(d,'zh')
    expect(d.locator('#network')).to_contain_text('相机或微信')
    expect(d.locator('#connectTitle')).to_have_text('用手机扫码')
    language(d,'en')
    pair(d,m)
    d.click('#settings')
    expect(d.locator('#version')).to_contain_text('AirSend')
    assert not re.search('[一-龥]',d.inner_text('#preferences')),d.inner_text('#preferences')
    d.click('#diagnose')
    expect(d.locator('#report')).to_be_visible()
    assert not re.search('[一-龥]',d.inner_text('#report')),d.inner_text('#report')
    d.keyboard.press('Escape')
    d.keyboard.press('Escape')
    m.tap('#skipGuide')
    expect(m.locator('#copy')).to_have_text('Copy to PC')
    m.tap('#info')
    assert not re.search('[一-龥]',m.inner_text('#help')),m.inner_text('#help')
    m.tap('#help .round')
    sent=[]
    def copy(route):
        sent.append(route.request.post_data_json)
        if len(sent)==1:
            route.fulfill(status=409,json={'error':'电脑已暂停接收'})
        else:
            route.fulfill(json={'msg':'已复制到电脑剪贴板'})
    m.route('**/api/copy',copy)
    # WebKit 的拦截路由拿不到 Blob 请求体。在 fetch 边界核对实际字节，并禁止网络写入。
    m.route('**/api/copyImage',lambda route:route.abort())
    m.add_init_script("""
      window.images=[]
      const realFetch=window.fetch
      window.fetch=async(url,options)=>{
        if(url!='/api/copyImage')return realFetch(url,options)
        const data=await options.body.arrayBuffer()
        window.images.push(Array.from(new Uint8Array(data)))
        window.photoHeaders=options.headers
        return new Response(JSON.stringify({msg:'已复制到电脑，可在应用或文件夹按 Ctrl + V'}))
      }
    """)
    expect(m.locator('#pasteLocal')).to_have_count(0)
    expect(m.locator('#attach button:visible')).to_have_text(['Photos','Files'])
    draft=m.locator('#draft')
    m.fill('#draft','AB')
    draft.evaluate('el=>el.setSelectionRange(1,1)')
    # 模拟系统粘贴。原生文字插入由浏览器处理，页面不应拦截。
    assert draft.evaluate("""el=>{
        const data=new DataTransfer()
        data.setData('text/plain','照片')
        const event=new Event('paste',{bubbles:true,cancelable:true})
        Object.defineProperty(event,'clipboardData',{value:data})
        return el.dispatchEvent(event)
    }""")
    m.keyboard.insert_text('照片')
    expect(draft).to_have_value('A照片B')
    assert not sent
    language(m,'zh')
    expect(draft).to_have_value('A照片B')
    expect(m.locator('#copy')).to_have_text('复制到电脑')
    m.reload()
    expect(draft).to_have_value('A照片B')
    expect(m.locator('#copy')).to_have_text('复制到电脑')
    language(m,'system')
    m.tap('#copy')
    expect(m.locator('#msg')).to_contain_text('paused')
    expect(draft).to_have_value('A照片B')
    m.tap('#copy')
    expect(draft).to_have_value('')
    expect(m.locator('#msg')).to_contain_text('Ctrl')
    assert [x['text'] for x in sent]==['A照片B']*2
    png=photo_batch()[0]['buffer']
    assert draft.evaluate("""(el,b)=>{
        const data=new DataTransfer()
        data.items.add(new File([Uint8Array.from(atob(b),c=>c.charCodeAt(0))],'clipboard.png',{type:'image/png'}))
        const event=new Event('paste',{bubbles:true,cancelable:true})
        Object.defineProperty(event,'clipboardData',{value:data})
        return !el.dispatchEvent(event)
    }""",base64.b64encode(png).decode())
    expect(m.locator('#copyImage')).to_be_enabled()
    m.fill('#draft','照片')
    expect(m.locator('#copyImage')).to_be_hidden()
    language(m,'zh')
    expect(draft).to_have_value('照片')
    m.fill('#draft','')
    expect(m.locator('#copyImage')).to_have_text('复制到电脑')
    capture(m,'clipboard-'+engine+'-photo',['#host','#current'])
    language(m,'en')
    assert not m.evaluate("window.images")
    m.tap('#copyImage')
    expect(m.locator('#msg')).to_contain_text('Ctrl')
    images=m.evaluate('window.images')
    assert len(images)==1 and bytes(images[0])==png
    headers=m.evaluate('window.photoHeaders')
    assert headers['X-Photo-Name']=='clipboard.png' and int(headers['X-Preview-Bytes'])==len(png)
    expect(m.locator('#readyFile')).to_be_hidden()
    expect(m.locator('#textActions')).to_be_visible()
    for width in (390,320):
        m.set_viewport_size({'width':width,'height':844})
        capture(m,'clipboard-'+engine+'-'+str(width),['#host','#current'])
        for selector in ['#attach','.bar','#textActions']:
            assert m.locator(selector).evaluate('el=>el.scrollWidth<=el.clientWidth+1'),(selector,width)
    m.tap('#language')
    m.locator('#languageMenu').screenshot(path=str(receiver.root/('clipboard-'+engine+'-menu.png')))
    m.keyboard.press('Escape')
    expect(m.locator('#languageMenu')).to_be_hidden()
    assert not errors,errors
    print('PASS',engine,'language, drafts, native paste events, copy text/image, narrow layouts')


if __name__=='__main__':
    with sync_playwright() as pw:
        for engine in ['msedge','webkit']:
            with receiver.running():
                browser=(pw.chromium.launch(channel='msedge',args=['--no-proxy-server'])
                         if engine=='msedge' else pw.webkit.launch())
                check(browser,engine)
                browser.close()
