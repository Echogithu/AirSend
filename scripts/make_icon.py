"""用项目已有的 Edge 渲染矢量图标，打包为 Windows 多尺寸资源。"""
import struct
from pathlib import Path
from playwright.sync_api import sync_playwright

root = Path(__file__).resolve().parents[1]
sizes = (16, 24, 32, 48, 64, 128, 256)


def windows_icon(frames):
    # ICO 中 256 像素的宽高字段编码为 0。
    index = bytearray(struct.pack("<HHH", 0, 1, len(frames)))
    data = bytearray()
    offset = 6 + 16 * len(frames)
    for size, frame in frames.items():
        side = size % 256
        index.extend(struct.pack("<BBBBHHII", side, side, 0, 0, 1, 32, len(frame), offset + len(data)))
        data.extend(frame)
    return index + data


def render(page):
    source = root / "icons/AirSend.svg"
    page.goto(source.as_uri())
    frames = {}
    for size in (*sizes, 192):
        page.set_viewport_size({"width": size, "height": size})
        png = page.screenshot(omit_background=True)
        if size == 192:
            (root / "web/icon.png").write_bytes(png)
        else:
            frames[size] = png
    ico = windows_icon(frames)
    source.with_suffix(".ico").write_bytes(ico)


if __name__ == "__main__":
    with sync_playwright() as pw:
        browser = pw.chromium.launch(channel="msedge", headless=True)
        page = browser.new_page()
        render(page)
        browser.close()
