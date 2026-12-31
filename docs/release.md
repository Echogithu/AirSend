# 轻送 AirSend · v0.5.0-beta.1

**手机说话，电脑打字。** 用手机键盘听写，核对文字后点「直接粘贴」，就能把文字贴到 Windows 当前输入框。也可以粘贴图文、复制到电脑或保存文件。手机用浏览器，无需下载同名 App。

### 下载 Windows x64 版

在本版本的 **Assets** 里选一个。第一次体验建议用便携版。

| 文件 | 用法 |
| --- | --- |
| `AirSend-Portable.zip` | 解压后双击「轻送 AirSend.exe」 |
| `AirSend-Setup.exe` | 安装到当前用户，可选桌面图标和登录启动 |
| `SHA256SUMS.txt` | 校验下载的安装包或便携包，无需运行 |

请认准 [Echogithu/AirSend](https://github.com/Echogithu/AirSend)。Source code 是源码。程序尚未签名，在下载目录打开 PowerShell，按所选文件运行 `Get-FileHash .\AirSend-Portable.zip` 或 `Get-FileHash .\AirSend-Setup.exe`，与同一版本校验文件中对应文件名的 SHA-256 比较。不一致请勿运行。不要关闭系统防护。

### 这次有什么变化

- 电脑确认接收手机后，可将文字、截图和文件一起发到手机。支持拖入多个文件，单个或打包下载。升级后请刷新手机页面。

### 已有功能

- 常见 JPEG 和 PNG 只传一次，复制和直接粘贴都减少了图片处理时间。
- 选一张照片点「复制到电脑」，再到聊天框、文档或文件夹按 Ctrl + V。复制使用临时原件，请在 24 小时内粘贴。需要保存到收件夹时点「发送原图」。
- 首页最多显示 3 条最近收件。点文件名定位，点「打开收件夹」查看全部。

### 连接和升级

- 无需修改 Windows 网络类型。手机和电脑连到同一个可信的家庭网络，在电脑打开轻送，用手机扫码，核对两端四位数字后在电脑批准。
- 可以只连接这一次，最长 8 小时。退出程序或检测到换网后失效。在家也可选择记住设备 90 天，换网络需重新批准。
- 升级前等传输结束，从托盘退出轻送。安装版运行新安装包，便携版替换原文件。重新打开，在「接收设置」核对版本，并刷新手机页面。

默认 HTTP 未加密，限可信私网，不传敏感内容。支持手机浏览器与 Windows x64 互传。粘贴前确认目标应用和光标位置，核对电脑结果后再重试。反馈请注明版本、系统和复现步骤，遮挡地址、配对信息及个人内容。

---

### AirSend for Windows x64 · Beta 7

Common JPEG and PNG photos travel once. **Copy to PC** uses a temporary file for folder pastes. Paste within 24 hours, or choose **Send original** to keep a copy in the inbox. The home screen lists up to three recent files.

Dictate with your phone keyboard, review the text and tap **Paste on PC**. You can also paste pictures with a caption, copy to the Windows clipboard or save files. No phone app required. On your PC, type, paste screenshots or drop files and click Send. On your phone, open the inbox to copy text or download files.

Under **Assets**, extract `AirSend-Portable.zip` and run `轻送 AirSend.exe`, or run `AirSend-Setup.exe` for optional shortcuts and startup. Source archives contain code only. Builds are unsigned. Verify the source and compare the PowerShell `Get-FileHash` result for your download against the matching entry in `SHA256SUMS.txt`. Do not run a mismatched download.

You can connect without changing the Windows network category. Connect both devices to a trusted home network, scan the QR code, compare the four digits and approve on the PC. Access lasts up to eight hours or you can remember the device for 90 days on that network. **HTTP is unencrypted. Avoid public Wi-Fi and sensitive content.**

Before upgrading, finish transfers and quit from the tray. Run the new installer or replace the portable files. Check the version in **Settings** and reload the phone page. Check the destination before pasting and verify the result before retrying.
