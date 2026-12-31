# 构建与测试

## 构建

在 Windows x64 上安装[仍受官方支持的 Go](https://go.dev/doc/devel/release#policy) 补丁版本，以及提供 `windres` 的 64 位 MinGW 工具链。确认 PowerShell 能运行这两个命令。在仓库根目录执行以下命令。

```powershell
go version
go mod verify
./build.ps1
```

v0.5.0-beta.2 使用 Go 1.27.5 验证。若本机默认 Go 较旧，可在当前 PowerShell 会话中设置 `$env:GOTOOLCHAIN = "go1.27.5"` 再执行上述命令。第一次构建需要下载 Go 依赖。网页直接编入程序，无需 Node.js。默认只构建本地测试程序。

| 输出 | 用途 |
| --- | --- |
| `dist/轻送 AirSend.exe` | 本地测试入口。先从托盘退出已运行的轻送，再双击此文件。到「接收设置」核对版本并刷新手机页面。 |
| `dist/v<版本>/AirSend-Portable.zip` | 便携包。包含程序、`先看这里.txt`、`LICENSE` 和 `THIRD-PARTY.txt`。 |
| `dist/v<版本>/AirSend-Setup.exe` | 给用户安装或更新。日常使用从桌面快捷方式启动。 |
| `dist/v<版本>/SHA256SUMS.txt` | 安装包与便携包的 SHA-256 校验值。 |

## 本地版本管理

- 用 `./build.ps1 -Package` 生成便携包。需要安装包时用下方 `-Installer` 命令，两种包一起生成。已有安装包的版本请用 `-Installer` 重建，避免校验值过期。
- 打包成功后，脚本按 `settings.go` 的版本写入 `dist/v<版本>/`，同步更新 `dist/轻送 AirSend.exe`。脚本不会退出运行中的程序或更新本机安装版。
- 本地打包按更新日志从新到旧保留最近两个完整版本。更早的版本先列清单，输入 `y` 才送入 Windows 回收站。直接回车或非交互运行均保留。只看清单用 `./scripts/trim-releases.ps1 -Preview`，单独清理时去掉 `-Preview`。
- 清理限于 `dist` 下的标准版本目录。跳过含额外文件、子目录、链接或缺失产物的目录。归档、备份、安装目录和用户数据不参与。
- 临时打包可用 `./build.ps1 -Package -OutputDir .checks/dev`。自定义输出目录（当前版本目录除外）、沙盒和 GitHub Actions 不触发同步或清理。GitHub Actions 仍从 `dist` 根目录收集三个发行文件。

## 安装包

安装器使用 Inno Setup。以下命令下载固定版本，核对 SHA-256 和 Windows 签名后使用便携编译器。首次运行需要网络。在 Windows PowerShell 或 PowerShell 7 中执行。

```powershell
./scripts/get-inno.ps1
./build.ps1 -Installer -ISCC .checks/inno7/ISCC.exe
./build.ps1 -Installer -Sandbox -ISCC .checks/inno7/ISCC.exe -OutputDir .checks/setup
python -B tests/installer.py .checks/setup
```

分发文件为 AirSend-Setup.exe、AirSend-Portable.zip、SHA256SUMS.txt。测试构建禁用系统快捷方式、启动注册和卸载项写入，使用独立的 19885、19886 回环端口。不要分发测试安装包。

工作流检查主分支、拉取请求和版本标签，也可手动运行。它会解压刚生成的便携包，在 Edge 和 WebKit 中运行双向传输回归。只有推送与源码版本一致的 v 开头标签，才会在检查通过后生成 Release 草稿。发布前由维护者人工复核签名状态、校验值和内测结果。

## 双向传输检查

- 用当前测试程序运行 `python -B tests/phase2.py`，需要 Edge 和 Playwright WebKit。覆盖真实回环配对、混合发送、原件下载、设备隔离与撤回。使用测试浏览器模拟无法访问剪贴板的情况。
- `go test -race -run TestDailyOutbox ./...` 覆盖权限、生命周期与附件清理。设置环境变量 `AIRSEND_LARGE_TEST=1` 后运行 `go test -count=1 -run 'Test(OutboxGiB|StreamGiB)$' ./...` 可验证两种方向的 1 GiB 传输，需要足够的临时磁盘空间。

## 代码位置

- 根目录的 Go 文件负责托盘、局域网服务、配对、剪贴板和粘贴。`service.go` 处理请求校验和手机操作，`admin.go` 处理本机管理命令，`transfer.go` 负责流式收件。
- `web/` 中 desktop.js 管理电脑界面，attachments.js 管理附件，app.js 管理连接、输入和操作。传输上限来自 limits.go。clipboard.js 处理系统粘贴的图片，i18n.js 和 en.js 处理网页语言。新增静态文件时检查 `service.go` 中的嵌入清单和路由。
- 图标源文件是 `icons/AirSend.svg`。需要更新时，安装下方测试依赖后运行 `python -B scripts/make_icon.py`，核对 `icons/AirSend.ico` 与 `web/icon.png` 后重新构建。
- `tests/` 包含 Windows 和浏览器集成测试。`docs/先看这里.txt` 是随包分发的离线指南。

## 验证

先执行上方构建，再做如下检查。Windows x64 需要支持竞态检测的 C 编译器。在 Go 1.27.5 与 TDM-GCC-64 的测试环境中，干净检出后直接跑竞态测试会报 `0xc0000139`。构建脚本会先用 `windres` 生成 `icon_windows_amd64.syso`，生成后测试通过。该资源无需提交。

```powershell
go vet ./...
go test -race -count=1 -v -run 'Test(Pair|InboundGuards|Inbox|NoLateDelivery|AddressRefreshDoesNotBlockInput|Image.*|Daily.*)$' ./...
```

浏览器测试使用已安装的 Microsoft Edge。以下环境用 Python 3.13 验证。请先完成构建。

```powershell
python -m venv .venv
.\.venv\Scripts\python.exe -m pip install -r tests/requirements.txt
.\.venv\Scripts\python.exe -B tests/integration.py --headless-only
.\.venv\Scripts\python.exe -B tests/phase1.py
```

默认测试 `dist/轻送 AirSend.exe`。要验证解压后的程序，可设置环境变量 `AIRSEND_TEST_EXE` 为它的完整路径。浏览器测试使用独立数据和回环端口 19765、19766。无界面模式覆盖配对、重连、主题、回执和可选 HTTPS 入口。

`tests/phase1.py` 检查两台浏览器、独立撤权、设置、历史、图片排序和批量重试。测试文件夹在 .checks 下。自定义端口和数据目录时，测试程序不写入登录启动设置。

用 Playwright WebKit 复查 iPhone 13 尺寸下的弹窗、选图回调与缩略图复用，可在相同虚拟环境里运行以下命令。测试模拟浏览器收到的文件和粘贴事件，不能测到 iOS 系统相册的点击响应。

```powershell
python -m playwright install webkit
python -B tests/mobile_test.py
python -B tests/beta2.py
python -B tests/beta5.py
```

以下测试需要单独运行。

- **大文件**　设置 `$env:AIRSEND_LARGE_TEST='1'` 后运行 `go test -count=1 -v -run '^TestStreamGiB$' .`。使用临时目录和回环 HTTP，至少需要 1 GiB 可用空间。

- **桌面粘贴**　`tests/desktop_test.py` 与不带 `--headless-only` 的 `tests/integration.py` 会控制前台窗口和剪贴板。先保存工作，使用专门的测试桌面，运行期间不要操作电脑。
- **局域网**　在可信家庭网络中运行 `tests/daily_lan_test.py`，传入本机 IPv4 地址和前缀长度。该测试使用 19781、19782 端口，检查二维码、网络恢复和批量传输。
- **手机实测**　用手机相机扫码，在记事本试一次听写和粘贴。再试一次锁定后切换窗口、图文混合粘贴和保存原图。浏览器模拟无法验证手机输入法和系统相机。

## 长时间运行和输入演示

在上述虚拟环境中，设置 `AIRSEND_TEST_EXE` 指向待验收的程序。以下脚本使用独立的回环端口和数据，不可同时运行。

- `python -B tests/soak.py --seconds 120` 每 5 秒左右检查手机连接状态和 Windows 接收进程的工作集，每分钟传一个示例文件并核对内容及数量。日志在本次测试目录的 `soak.jsonl`。专用测试机上用 `--seconds 86400` 运行一天，保持唤醒并检查日志里的采样间隔。回环测试不能代表手机切后台和 Wi-Fi 漫游。
- 安装 Pillow 后，`python -B tests/paste_demo.py` 用真实手机网页和示例文字生成 `.checks/paste-preview.gif`。脚本模拟目标应用和粘贴响应，画面标明模拟。检查每一帧后才能用于 README。
- 仅在独立 Windows 测试桌面使用 `python -B tests/paste_demo.py --desktop`。它会激活测试专用的 Edge 输入框、锁定该窗口并通过接收端粘贴，要求收到一次真实粘贴事件且内容完全一致，输出 `.checks/paste-windows.gif`。两种模式都没有调用手机麦克风。

## 发布前

参阅[试用清单与 GitHub 发布步骤](beta.md)和[版本说明草稿](release.md)。

1. 核对 `settings.go` 中的版本号和 [更新日志](../CHANGELOG.md) 的最新版本。日志按用户能感知的变化编写，保留在源码仓库，打包脚本会校验 ZIP 内的文件并输出整个 ZIP 的 SHA-256。
2. 更新 Go 或第三方依赖后，按实际使用的版本核对 `THIRD-PARTY.txt` 中的版权和许可全文。
3. 用受支持的 Go 工具链构建 ZIP。记录 `go version` 和 ZIP 校验值，再将压缩包解压到独立目录。设置 `AIRSEND_TEST_EXE` 指向解压后的程序，执行上面的浏览器回归。测试会检查运行版本与更新日志是否一致。

核对 `git status --short --untracked-files=all`。测试目录 `.checks/` 可能包含截图、临时授权和证书。它和 `dist/` 都不进入源码仓库。请只分发上方列出的三个发行文件。程序没有数字签名。

已有设备沿用原数据目录、浏览器 Cookie 和通信请求头。修改这些标识前先验证旧设备能否继续连接。

重录中英文 README 素材前，设置 `AIRSEND_TEST_EXE` 并安装 Pillow。运行 `python -B tests/demo.py` 会在隔离的接收端和无头 Edge 中录制双向传输，逐字节核对收到的文件，并生成带有模拟标识的听写与粘贴示意。中文素材写入 `docs/media/`，英文素材写入 `docs/media/en/`。脚本使用示例设备名和应用名，无需操作日常桌面、剪贴板或麦克风。提交前逐帧确认没有真实设备名、地址或配对信息。
