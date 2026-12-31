<p align="center"><img src="web/icon.png" alt="" width="64" height="64"></p>
<h1 align="center">轻送 AirSend</h1>
<p align="center"><strong>手机和 Windows 电脑互传文字、照片和文件。</strong></p>
<p align="center">手机扫码，局域网直传。免装手机 App，免注册。</p>
<p align="center"><a href="#开始使用">开始使用</a> · <a href="docs/usage.md">使用指南</a> · <a href="README.en.md">English</a></p>

<p align="center">
  <a href="https://github.com/Echogithu/AirSend/releases/download/v0.5.0-beta.2/AirSend-Setup.exe"><img src="docs/media/download.svg" alt="下载 Windows x64 安装版" width="222" height="44"></a><br>
  <a href="https://github.com/Echogithu/AirSend/releases/download/v0.5.0-beta.2/AirSend-Portable.zip">便携版 ZIP</a> · <a href="https://github.com/Echogithu/AirSend/releases/tag/v0.5.0-beta.2">v0.5.0-beta.2</a> · x64
</p>

- **手机 → 电脑**　用手机听写，直接贴进电脑的聊天框。也能传照片原图和文件。
- **电脑 → 手机**　拖入文件，附上文字一起发。手机上可以复制文字、保存图片或下载文件。

<p align="center"><img src="docs/media/to-phone.gif" width="780" alt="电脑上写好集合时间，拖入周末计划 PDF 一起发送，手机打开收件箱下载文件"></p>

## 开始使用

电脑端选一个包即可。手机端用浏览器打开。

- **[安装版](https://github.com/Echogithu/AirSend/releases/download/v0.5.0-beta.2/AirSend-Setup.exe)（推荐）**　双击安装，可创建桌面快捷方式、设置登录时启动。
- **[便携版](https://github.com/Echogithu/AirSend/releases/download/v0.5.0-beta.2/AirSend-Portable.zip)**　解压后双击 `轻送 AirSend.exe`，无需安装。

> 默认连接未加密。只在可信的家庭网络使用，避开公共 Wi-Fi，不要传密码、证件或私密文件。

1. 手机和电脑连同一个 Wi-Fi。电脑用网线接同一台路由器也可以。
2. 在电脑打开轻送，用手机相机或微信扫屏幕上的二维码。
3. 在电脑核对网络名称。确认是自己发起的请求，两边的 4 位数字一致，再点「允许配对」。

经常用这台手机，可以勾选「在此网络记住这台设备 90 天」，再把手机网页收藏或添加到主屏幕。下次在同一网络打开轻送和收藏的页面即可。

## 从手机发到电脑

**语音输入**　先点一下电脑上的聊天框。用手机键盘的麦克风听写，核对文字和应用名，点「直接粘贴」。轻送不会替你按回车。

<p align="center"><img src="docs/media/paste-preview.gif" width="780" alt="手机核对听写文字后点直接粘贴，文字出现在电脑输入框。听写和电脑粘贴为模拟演示"></p>

| 想做什么 | 在手机上怎么做 |
| --- | --- |
| 稍后在电脑上粘贴 | 点「复制到电脑」替换电脑剪贴板的内容。需要时在电脑按 **Ctrl + V**。 |
| 把截图和说明一起贴进聊天框 | 点「照片」，选图并输入说明，点「粘贴图片和文字」。聊天框需要支持图片。 |
| 把照片原件存到电脑 | 点「照片」选图，再点「发送原图」。多张时点「发送全部原图」。 |
| 传 PDF、视频等文件 | 点「文件」选好文件，再点「发送到电脑」。在电脑点「打开收件夹」查看。 |

**复制和保存有什么区别？** 只选一张照片时，点「复制到电脑」后，在聊天框按 **Ctrl + V** 贴图，在文件夹按 **Ctrl + V** 粘贴原文件。请在 24 小时内粘贴。复制不会在收件夹留副本。「发送原图」会把浏览器提供的原文件保存到收件夹。

<details>
<summary>查看手机输入界面和多文件发送演示</summary>

<p align="center">
  <img src="docs/media/phone.png" width="42%" alt="手机上已输入文字，目标应用为记事本">
  <img src="docs/media/send.gif" width="42%" alt="选择三个文件，移除草稿，再把两份清单发到电脑">
</p>

</details>

## 从电脑发到手机

1. 保持手机上的轻送网页打开。如果有多台手机在线，先在电脑上选择接收的手机。
2. 在「发到手机」里打字、按 **Ctrl + V** 粘贴截图，或直接拖入文件。点「发送」或按 **Ctrl + Enter** 一起发出。
3. 在手机上点新消息，或打开右上角的「手机收件箱」。待接收内容会在 10 分钟后过期。

| 想做什么 | 在手机收件箱里怎么做 |
| --- | --- |
| 复制文字 | 点「复制文字」。如果浏览器不允许，再长按文字选「复制」。 |
| 保存到相册 | 长按图片，选择保存。只收到照片时，存好后点「已保存，完成」。 |
| 下载原文件 | 点「下载原图」或「下载文件」。多个文件可以「打包下载」。 |

**下载后去哪找？** iPhone 用 Safari 下载的文件在「文件」App →「下载」里，图片也不会自动进相册。其他手机可在文件管理里找「下载」。

<details>
<summary>查看电脑上的发送框、已配对设备和最近收到的文件</summary>

<p align="center"><img src="docs/media/desktop.png" width="820" alt="电脑左侧是发到手机和我的设备，右侧是最近收到的文件和打开收件夹按钮"></p>

</details>

## 常见问题

**扫码打不开？** 微信里打不开时，换手机相机扫码。也可以在电脑点「无法连接？」，选「数字地址」，在手机浏览器输入显示的网址，再填 8 位配对码。仍打不开时，在电脑点「接收设置 → 连接诊断」。

**关了页面怎么回来？** 电脑上再次双击轻送。手机上打开收藏的网页，或在电脑点「手机扫码连接」重新扫码。要完全退出，在 Windows 托盘菜单点「退出轻送」。

**一次能传多少？**

| 方向 | 每次上限 |
| --- | --- |
| 手机 → 电脑，选「照片」 | 粘贴 10 张，发送原图 20 张，每张 64 MB。更大的照片用「文件」发送。 |
| 手机 → 电脑，选「文件」 | 10 个文件，**每个**最多 1 GB。 |
| 电脑 → 手机 | 10 个附件，**合计**最多 1 GB。 |

**怎么更新？** 等传输结束后退出轻送。安装版运行新安装包，便携版先备份再解压到原位置。重新打开，在「接收设置」核对版本号，再刷新手机页面。

点顶部的地球图标切换中英文。更多操作见[使用指南](docs/usage.md)。

## 版本与开发

公开测试版请到 [GitHub Releases](https://github.com/Echogithu/AirSend/releases) 更新。**Code → Download ZIP** 下载的是源码。Mac 版仍在规划中。

<details>
<summary>核对下载文件</summary>

程序尚未签名。在下载目录打开 PowerShell，运行 `Get-FileHash .\AirSend-Portable.zip` 或 `Get-FileHash .\AirSend-Setup.exe`，与同版 [`SHA256SUMS.txt`](https://github.com/Echogithu/AirSend/releases/download/v0.5.0-beta.2/SHA256SUMS.txt) 中对应的值核对。不一致请勿运行。请勿关闭系统防护。

</details>

反馈问题请附版本、手机系统和浏览器、目标应用、操作步骤和实际结果。截图请遮住二维码、配对码、地址和私人内容。

[更新日志](CHANGELOG.md) · [试用清单](docs/beta.md) · [安全与数据说明](SECURITY.md) · [构建和测试](docs/development.md) · [贡献指南](CONTRIBUTING.md)

本项目采用 [MIT 许可证](LICENSE)，版权署名为 AirSend contributors。依赖的许可见 [THIRD-PARTY.txt](THIRD-PARTY.txt)。
