"""回环配对、真实收件、暂停和重新打开。拦截前台窗口、剪贴板操作。"""
from playwright.sync_api import expect, sync_playwright
from beta2 import language
from phase1 import pair, capture
from integration import photo_batch
import receiver
import cv2
import numpy as np


def check(browser, engine):
    d = browser.new_page(locale="zh-CN", viewport={"width": 1100, "height": 810})
    m = browser.new_page(locale="zh-CN", viewport={"width": 390, "height": 844},
                         is_mobile=True, has_touch=True, color_scheme="dark")
    errors = []
    for p in (m, d):
        p.on("pageerror", lambda e: errors.append(str(e)))
        p.set_default_timeout(8000)
    d.goto(receiver.pc)
    expect(d.locator("#qr")).to_be_visible()
    d.click("#fallback summary")
    expect(d.locator("#guide")).to_contain_text("微信")
    pair(d, m)
    m.tap("#skipGuide")
    m.tap("#bookmark summary")
    expect(m.locator("#bookmarkTip")).to_be_visible()
    capture(m, "beta5-"+engine+"-entry", ["#host", "#current"])
    m.tap("#dismissBookmark")
    m.reload()
    expect(m.locator("#work")).to_be_visible()
    expect(m.locator("#bookmark")).to_be_hidden()
    pdf = {"name": "示例.pdf", "mimeType": "application/pdf", "buffer": b"%PDF-1.4 test"}
    m.set_input_files("#files", pdf)
    expect(m.locator("#fileTarget")).to_be_visible()
    expect(m.locator("#lock")).to_be_hidden()
    expect(m.locator("#upload")).to_have_text("发送到电脑")
    d.click("#pause")
    expect(m.locator("#pausedHint")).to_contain_text("恢复接收")
    expect(m.locator("#pausedHint")).to_be_visible()
    expect(m.locator("#upload")).to_be_disabled()
    capture(m, "beta5-"+engine+"-pause", ["#host"])
    language(m, "en")
    expect(m.locator("#pausedHint")).to_contain_text("Resume")
    expect(m.locator("#fileTarget")).to_have_text("PC inbox")
    expect(m.locator("#upload")).to_have_text("Send to PC")
    d.click("#pause")
    expect(m.locator("#pausedHint")).to_be_hidden()
    expect(m.locator("#upload")).to_be_enabled()
    assert not receiver.command("status")["recent"]
    m.focus("#draft")
    m.tap("#upload")
    expect(m.locator("#readyFile")).to_be_hidden()
    expect(m.locator("#lock")).to_be_visible()
    expect(d.locator("#receipts button")).to_contain_text(pdf["name"])
    assert (receiver.run/"Inbox"/pdf["name"]).read_bytes() == pdf["buffer"]
    requests = []

    def show(route):
        requests.append(route.request.post_data_json)
        route.fulfill(json={"ok": True, "foreground": False, "inbox": r"D:\AirSend 收件夹"})

    d.route("**/api/inbox", show)
    d.click("#inbox")
    expect(d.locator("#inboxResult")).to_contain_text("任务栏")
    d.locator("#receipts button").press("Enter")
    expect(d.locator("#inboxPath")).to_be_visible()
    assert requests == [{"text": ""}, {"text": pdf["name"]}]
    capture(d, "beta5-"+engine+"-inbox", ["#name", "#deviceList"])
    d.unroute("**/api/inbox", show)
    (receiver.run/"Inbox"/pdf["name"]).rename(receiver.run/"moved.pdf")
    d.click("#receipts button")
    expect(d.locator("#inboxNote")).to_contain_text("文件已移动")
    print("PASS", engine, "bookmark, paused PDF, resume with no auto-send, locate, missing file")

    photo = photo_batch()[1]
    requests.clear()
    m.route("**/api/copyImage", lambda route: route.abort())
    # 在 fetch 边界检查原件只传一次，不改测试机的系统剪贴板。
    m.evaluate("""() => {
      const send = window.fetch
      window.copies = []
      window.fetch = async (url, options) => {
        if (url !== '/api/copyImage') return send(url, options)
        const bytes = new Uint8Array(await options.body.arrayBuffer())
        const n = Number(options.headers['X-Preview-Bytes'])
        window.copies.push([decodeURIComponent(options.headers['X-Photo-Name']),
          n, Array.from(bytes)])
        if(window.copies.length===1)return new Response(JSON.stringify({msg:'已复制到电脑，可在应用或文件夹按 Ctrl + V'}))
        return new Response(JSON.stringify({error:'电脑剪贴板已变化，未复制图片'}),{status:409})
      }
    }""")

    def send_original(route):
        requests.append(route.request.headers.get("x-copy-photo"))
        route.fulfill(json={"msg": "已保存到电脑收件夹 · photo1.jpeg"})

    m.route("**/api/file?*", send_original)
    m.set_input_files("#photos", photo)
    expect(m.locator("#copyFile")).to_have_count(0)
    expect(m.locator("#copyImage")).to_have_text("Copy to PC")
    expect(m.locator("#copyHint")).to_have_count(0)
    m.set_viewport_size({"width": 320, "height": 740})
    capture(m, "beta5-"+engine+"-copy-en", ["#host", "#current"])
    language(m, "zh")
    m.set_viewport_size({"width": 390, "height": 844})
    expect(m.locator("#fileActions button:visible")).to_have_text(["复制到电脑","粘贴图片"])
    capture(m, "beta5-"+engine+"-copy", ["#host", "#current"])
    m.tap("#copyImage")
    expect(m.locator("#msg")).to_contain_text("文件夹按 Ctrl + V")
    assert not requests
    copies = m.evaluate("window.copies")
    assert len(copies)==1
    name, size, original = copies[0]
    assert name==photo["name"] and size==len(photo["buffer"])
    assert bytes(original)==photo["buffer"]
    expect(m.locator("#readyFile")).to_be_hidden()
    expect(m.locator("#textActions")).to_be_visible()
    m.set_input_files("#photos", photo)
    m.tap("#copyImage")
    expect(m.locator("#msg.bad")).to_contain_text("未复制")
    expect(m.locator("#upload")).to_be_enabled()
    expect(m.locator("#preview")).to_be_visible()
    expect(m.locator("#copyImage")).to_be_enabled()
    m.fill("#draft", "保留文字")
    expect(m.locator("#copyImage")).to_be_hidden()
    m.tap("#upload")
    expect(m.locator("#readyFile")).to_be_hidden()
    expect(m.locator("#draft")).to_have_value("保留文字")
    assert requests == [None] and m.evaluate("window.copies.length")==2
    m.fill("#draft", "")
    # 4032×3024 超过旧的 1200 万像素边界。检查快路径及大图回退的两种负载。
    for width, height, direct in [(4032,3024,True),(4608,3456,False)]:
        img = np.full((height,width,3), (36,128,212), np.uint8)
        payload = cv2.imencode(".jpg", img)[1].tobytes()
        m.set_input_files("#photos", {"name":"portrait.jpg","buffer":payload,"mimeType":"image/jpeg"})
        expect(m.locator("#copyImage")).to_be_enabled(timeout=15000)
        result=m.evaluate("""async () => {
          const meta={}, source=photos[0]
          const copy=await packCopy(source,meta)
          const paste=await packImages({})
          const original=await source.arrayBuffer()
          const tail=new Uint8Array(await copy.slice(copy.size-source.size).arrayBuffer())
          const exact=new Uint8Array(original).every((v,i)=>v===tail[i])
          return [copy===source,paste===source,exact,copy.size,meta.previewBytes]
        }""")
        assert result[:3]==[direct,direct,True],result
        assert result[3]==len(payload)+(0 if direct else result[4])
        m.tap("#cancel")
    assert not requests[1:] and m.evaluate("window.copies.length")==2
    print("PASS",engine,"4032x3024 JPEG sent once, large fallback retains exact original")
    assert not errors, errors
    print("PASS", engine, "single JPEG original, clipboard conflict, original only, draft")


if __name__ == "__main__":
    with sync_playwright() as pw:
        run = receiver.run
        for engine in ("msedge", "webkit"):
            receiver.run = run / engine
            with receiver.running():
                browser = (pw.chromium.launch(channel="msedge", args=["--no-proxy-server"])
                           if engine == "msedge" else pw.webkit.launch())
                check(browser, engine)
                browser.close()
