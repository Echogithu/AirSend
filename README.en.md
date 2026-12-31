<p align="center"><img src="web/icon.png" alt="" width="64" height="64"></p>
<h1 align="center">AirSend</h1>
<p align="center"><strong>Share text, photos, and files between your phone and Windows PC.</strong></p>
<p align="center">Scan a QR code to connect over your local network. No phone app or account required.</p>
<p align="center"><a href="#get-started">Get started</a> · <a href="docs/usage.en.md">User guide</a> · <a href="README.md">简体中文</a></p>

<p align="center">
  <a href="https://github.com/Echogithu/AirSend/releases/download/v0.5.0-beta.2/AirSend-Setup.exe"><img src="docs/media/en/download.svg" alt="Download for Windows x64" width="246" height="44"></a><br>
  <a href="https://github.com/Echogithu/AirSend/releases/download/v0.5.0-beta.2/AirSend-Portable.zip">Portable ZIP</a> · <a href="https://github.com/Echogithu/AirSend/releases/tag/v0.5.0-beta.2">v0.5.0-beta.2</a> · x64
</p>

- **Phone → PC** — Dictate a message and paste it into a chat on Windows, or send original photos and files.
- **PC → Phone** — Drop a file into the text box and send it with a note. Copy the text or download the file on your phone.

<p align="center"><img src="docs/media/en/to-phone.gif" width="780" alt="Sending a meeting time and a PDF from Windows, then downloading the PDF from the phone inbox"></p>

## Get started

Choose one Windows x64 package. Your phone only needs a browser.

- **[Installer](https://github.com/Echogithu/AirSend/releases/download/v0.5.0-beta.2/AirSend-Setup.exe)** (recommended) — Run the installer to add a desktop shortcut or start AirSend when you sign in.
- **[Portable ZIP](https://github.com/Echogithu/AirSend/releases/download/v0.5.0-beta.2/AirSend-Portable.zip)** — Extract the ZIP and double-click `轻送 AirSend.exe`. No installation required.

> The default connection is unencrypted. Use AirSend only on a trusted home network. Avoid public Wi-Fi and never send passwords, ID documents, or private files.

1. Connect both devices to the same Wi-Fi network. Your PC can also use Ethernet on the same router.
2. Open AirSend on your PC. Scan the QR code with your phone’s camera or WeChat.
3. Check the network name on your PC. Click **Allow pairing** only if you started the request and the four digits match on both screens.

For regular use, select **Remember this device on this network for 90 days**. Bookmark the page or add it to your phone’s home screen. Next time, open AirSend on the same network and use your bookmark.

## From your phone to your PC

**Want to dictate a chat message?** Click the chat box on your PC. Tap the microphone on your phone’s keyboard and speak. Check the text and the app name, then tap **Paste on PC**. AirSend won’t press Enter for you.

<p align="center"><img src="docs/media/en/paste-preview.gif" width="780" alt="Reviewing a message and tapping Paste on PC. Dictation and the Windows paste are simulated."></p>

| What you want to do | On your phone |
| --- | --- |
| Paste later | Tap **Copy to PC** to replace the contents of the Windows clipboard. Press **Ctrl + V** on your PC when ready. |
| Paste a screenshot and caption | Tap **Photos**, select the image, type a caption, and tap **Paste both**. The app must accept pasted images. |
| Save original photos | Tap **Photos**, select your pictures, then tap **Send original** or **Send all originals**. |
| Send a PDF, video, or other file | Tap **Files**, select files, then tap **Send to PC**. Click **Open inbox** on your PC to find them. |

**Copy or save?** With one photo selected, **Copy to PC** lets you press **Ctrl + V** in a chat to paste the image or in a folder to paste the original file. Paste within 24 hours. The photo stays out of your inbox. **Send original** saves the file exactly as your browser supplied it.

<details>
<summary>See the phone interface and a multi-file transfer</summary>

<p align="center">
  <img src="docs/media/en/phone.png" width="42%" alt="A message ready to paste into Notepad">
  <img src="docs/media/en/send.gif" width="42%" alt="Selecting three files, removing a draft, and sending the other two files to the PC">
</p>

</details>

## From your PC to your phone

1. Keep the AirSend page open on your phone. If several phones are online, choose the recipient on your PC.
2. In **Send to phone**, type a note, press **Ctrl + V** to paste a screenshot, or drag files into the box. Click **Send** or press **Ctrl + Enter** to send everything together.
3. Tap the notification on your phone or open **Phone inbox** at the top right. Pending transfers expire after 10 minutes.

| What you want to do | In the phone inbox |
| --- | --- |
| Copy text | Tap **Copy text**. If the browser blocks it, touch and hold the text and choose **Copy**. |
| Save to Photos | Touch and hold the image and choose the save option. For photos only, tap **Done saving** when finished. |
| Download original files | Tap **Download original** or **Download file**. For multiple files, choose **Download as ZIP**. |

**Where did the download go?** On iPhone, look in **Files → Downloads** for Safari downloads. Images don’t automatically appear in Photos. On other phones, check **Downloads** in your file manager.

<details>
<summary>See the Windows composer, paired devices, and recently received files</summary>

<p align="center"><img src="docs/media/en/desktop.png" width="820" alt="Send to phone and My devices on the left, recently received files and Open inbox on the right"></p>

</details>

## Common questions

**What if scanning doesn’t work?** If WeChat stalls, try your phone’s camera. On the PC, you can also open **Trouble connecting?** and select **IP address**. Type the displayed URL into your phone browser and enter the eight-digit pairing code. If that fails, open **Settings → Diagnostics** on the PC.

**How do I get back after closing the page?** Double-click AirSend on your PC. On your phone, open your bookmark or scan again using **Connect phone** on the PC. To stop AirSend completely, choose **Quit AirSend** from the Windows system tray.

**How much can I send at once?**

| Direction | Limit per transfer |
| --- | --- |
| Phone → PC via **Photos** | Paste 10 photos or send 20 originals, up to 64 MB each. Use **Files** for larger photos. |
| Phone → PC via **Files** | 10 files, up to 1 GB **each**. |
| PC → Phone | 10 attachments, up to 1 GB **total**. |

**How do I update?** Wait for transfers to finish and quit AirSend. Run the new installer, or back up your portable app and extract the new version to the same folder. Reopen AirSend, check the version in **Settings**, and refresh the page on your phone.

Use the globe icon to switch between English and Simplified Chinese. See the [user guide](docs/usage.en.md) for more.

## Releases and development

Get public beta updates from [GitHub Releases](https://github.com/Echogithu/AirSend/releases). **Code → Download ZIP** contains only the source code. Mac support is planned.

<details>
<summary>Verify your download</summary>

The app is unsigned. Open PowerShell in your download folder and run `Get-FileHash .\AirSend-Portable.zip` or `Get-FileHash .\AirSend-Setup.exe`. Compare the result with the matching entry in [`SHA256SUMS.txt`](https://github.com/Echogithu/AirSend/releases/download/v0.5.0-beta.2/SHA256SUMS.txt) from the same release. If they differ, do not run the file. Keep Windows security protections enabled.

</details>

When reporting a problem, include the AirSend version, phone OS and browser, Windows app, steps, and what happened. Hide QR codes, pairing codes, addresses, and personal information in screenshots.

[Changelog (Chinese)](CHANGELOG.md) · [Beta checklist (Chinese)](docs/beta.md) · [Security and privacy](docs/security.en.md) · [Contribute, build and test](CONTRIBUTING.md#contributing-to-airsend)

AirSend is available under the [MIT license](LICENSE). Copyright © 2026 AirSend contributors. See [third-party notices](THIRD-PARTY.txt).
