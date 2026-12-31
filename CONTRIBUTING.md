# 参与轻送 AirSend

[English](#contributing-to-airsend) · [使用指南](docs/usage.md) · [本地开发](docs/development.md)

轻送支持手机向 Windows 听写和粘贴图文，也能双向传文字、照片和文件。欢迎先说说自己在哪一步卡住了。

## 报告问题

- 普通问题请附轻送版本、安装方式、Windows 版本、手机系统和浏览器、目标应用，以及最短复现步骤、预期和实际结果。连接失败时可摘录「接收设置 → 连接诊断」的异常提示。
- 用示例文字和文件复现。不要上传真实文件、设备名、网络地址、二维码、配对码或配置目录。涉及未经授权的操作或数据泄露，请走[私密反馈渠道](SECURITY.md#报告安全问题)。
- 功能建议请说明使用场景、现在的替代办法和希望省掉的步骤。涉及协议、存储、权限或新的客户端时，建议先开 Issue 讨论兼容性。

## 提交改动

1. 在 Windows x64 上从 `main` 新建分支。按[开发指南](docs/development.md)构建测试版。为了不占用日常版本，可使用下方的独立目录。
2. 每次集中解决一个问题。修复缺陷时尽量附能复现原问题的测试。页面改动同步核对中英文、深浅色、窄屏和键盘操作。
3. 运行受影响的测试。在 PR 中写明用户能看见的变化、验证环境、结果和未验证项。只提交源文件及必要的示例。提交前检查 `git diff --cached`，别带上本机数据或构建产物。

## Contributing to AirSend

AirSend supports phone dictation into Windows and two-way sharing of text, photos and files. Reports about confusing steps are welcome. Include the version, installation method, operating systems, browser, target app, steps, expected result and what happened. Use sample data. For security issues, [report privately](docs/security.en.md#report-a-security-issue).

Start a branch from `main`. Discuss changes to pairing, storage, permissions or device support before implementing them. Keep each PR focused. Include a regression test where possible, and describe what you tested and what remains unverified. Check both languages, themes, narrow screens and keyboard controls for UI changes.

### Windows x64

Use Go 1.27.5, PowerShell, MinGW-w64 with `windres` and `gcc`, Python 3.13 and Microsoft Edge. Run these commands from the repository root. The test receiver uses separate data and loopback ports 19765 and 19766.

```powershell
go mod verify
./build.ps1 -Package -OutputDir .checks/dev
go vet ./...
go test -race -count=1 -run 'Test(Pair|InboundGuards|Inbox|NoLateDelivery|AddressRefreshDoesNotBlockInput|Image.*|Daily.*)$' ./...
python -m venv .venv
.\.venv\Scripts\python.exe -m pip install -r tests/requirements.txt
$env:AIRSEND_TEST_EXE = (Resolve-Path '.checks/dev/轻送 AirSend.exe').Path
.\.venv\Scripts\python.exe -B tests/integration.py --headless-only
.\.venv\Scripts\python.exe -B tests/phase1.py
```

完整桌面测试会切换前台窗口并操作剪贴板，只在独立测试桌面运行。Full desktop tests control the foreground window and clipboard. Use a dedicated Windows test session. Keep `.checks/`, `dist/`, pairing data and certificates out of Git and bug reports.
