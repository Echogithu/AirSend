# AirSend · 轻送

[简体中文](README.md) · [Releases](https://github.com/Echogithu/AirSend/releases) · [Build and test](docs/development.md)

Use your phone keyboard or dictation to paste text and pictures into a Windows app. Send original photos and files to the same PC from your phone browser. No phone app or account is required.

**Private beta for Windows x64.** Ask the maintainer for a test build. The program is unsigned. Verify its source and compare its SHA-256 with the supplied checksums. GitHub’s source archive does not contain an executable.

**Use only on a trusted home network.** HTTP is unencrypted. Pairing controls access but cannot prevent interception or tampering. Never send credentials or sensitive files. Dictation is handled by the phone keyboard.

## Start in three steps

1. Connect both devices to the same home network. Run `AirSend-Setup.exe` or extract `AirSend-Portable.zip` and open `轻送 AirSend.exe`. Confirm the network name on the PC. Only Windows Private profiles are supported.
2. Scan the QR code with the phone camera. Match the numbers and approve the phone on your computer. Choose 90 days or uncheck trust for 8 hours.
3. Click an input field on the PC. Type or dictate on the phone, check the target app, then tap **Paste on PC**. AirSend does not press Enter.

![Windows receiver and recent files](docs/media/desktop.png)

<p align="center"><img src="docs/media/send.gif" width="265" alt="Selecting and sending files from a mobile browser"> <img src="docs/media/phone.png" width="265" alt="Preparing text for a PC"></p>

The demo transfers sample files over loopback. The target app name is anonymized. No text is sent to Notepad in this recording.

## Daily use

- Use the globe menu to switch between English and Simplified Chinese. Each browser remembers its own choice.
- Copy text, a link or one image on your phone. Press and hold the AirSend text field and choose **Paste**. Tap **Copy to PC** to replace the Windows clipboard. Press Ctrl+V on your PC. If your browser can’t paste an image, use **Photos**.
- **Paste on PC** pastes directly into the current app. Lock the target window to avoid pasting into another app.
- Paste up to 10 images followed by text. Save up to 20 originals at 64 MiB each, or 10 files at 1 GiB each. Keep the browser open. Check the destination before retrying an uncertain transfer.
- Bookmark the phone page. If it stops working, use **Settings → Diagnostics** and try the alternate QR code. Approve a new private network on the PC before reconnecting.
- Run the new installer to upgrade. For portable upgrades, exit from the tray and replace the program. Refresh the phone page. Uninstalling keeps preferences, pairing data and received files.

Windows-to-phone transfers and macOS support are planned. Reports should omit personal data, codes, QR images and addresses. See [security notes](SECURITY.md), [MIT license](LICENSE) and [third-party notices](THIRD-PARTY.txt).
