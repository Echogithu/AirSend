<p align="center"><img src="web/icon.png" alt="" width="64" height="64"></p>
<h1 align="center">轻送 AirSend</h1>
<p align="center"><strong>Dictate on your phone. Paste into the active Windows app.</strong></p>
<p align="center">Send photos and files, too. Scan to pair in your browser. No phone app required.</p>

- **Dictate a message.** Click a chat box on your PC. Dictate on your phone, review the text, then tap **Paste on PC**.
- **Paste a screenshot with a caption.** Pick a photo, add a note, and paste both into a chat or document on your PC.
- **Transfer files.** Save original photos, PDFs, and other files from your phone to your PC.

**Phone browser → Windows x64** only. Mac support and PC-to-phone transfers are planned.

[Get started](#get-started) · [User guide](docs/usage.en.md) · [Changelog (Chinese)](CHANGELOG.md) · [简体中文](README.md)

## Get started

Download the latest Windows version from [GitHub Releases](https://github.com/Echogithu/AirSend/releases).

- **Portable** — Extract `AirSend-Portable.zip` and double-click `轻送 AirSend.exe`. No installation required.
- **Installer** — Run `AirSend-Setup.exe`. You can add a desktop shortcut and start AirSend when you sign in.

> Use AirSend only on a trusted home network. The default connection is unencrypted. Avoid public Wi-Fi and never send passwords, ID documents, or private files.

### Pair your phone

1. Connect your phone and PC to the same Wi-Fi network. Your PC can also connect to the same router by Ethernet.
2. Open AirSend on your PC. Scan the QR code with your phone’s camera or WeChat.
3. Check the network name on your PC. Click **Allow pairing** only if you started the request and the four digits match on both screens.

For everyday use, select **Remember this device on this network for 90 days** and bookmark the page or add it to your phone’s home screen. Leave it unchecked for one session of up to 8 hours. The session ends if you quit AirSend or switch networks.

## Which button should I use?

<p align="center"><img src="docs/media/paste-preview.gif" alt="Dictate on the phone, review, then tap Paste on PC" width="780"></p>

Phone input and Windows paste shown side by side. Dictation and the receiving field are simulated.

- **Paste on PC** puts text where your cursor is. Click a text field on your PC. Type or use your phone keyboard’s dictation feature, then check the app name before you paste. AirSend won’t press Enter for you.
- **Copy to PC** lets you paste later. Press and hold the AirSend text field on your phone, then choose **Paste** to insert text, a link, or a single image. Tap **Copy to PC** to replace the Windows clipboard. Press **Ctrl + V** on your PC when ready.
- **Photos** lets you paste an image, add a caption and tap **Paste both**, or save the original. The receiving app must support pasting images.
- For one photo, **Copy to PC** lets you press **Ctrl + V** in a chat or document to paste the image, or in a folder to paste the original file. Paste within 24 hours. Only **Send original** saves the photo in the inbox.
- **Files** lets you choose files to transfer. Tap **Send to PC**, then click **Open inbox** on your PC to find them.

<details>
<summary>More screenshots and file transfer</summary>

<p align="center">
  <img src="docs/media/phone.png" width="38%" alt="AirSend on a phone with text ready to paste into Notepad">
  <img src="docs/media/send.gif" width="38%" alt="Choosing files on a phone, removing one, and saving the rest to a PC">
</p>

<p align="center"><img src="docs/media/desktop.png" alt="Paired devices and recently received files on Windows" width="820"></p>

On your PC, you can manage paired devices, open the inbox, or pause transfers. Go to **Settings** to change where files are saved.

</details>

## Common questions

**What if the QR code won’t open?** Check that both devices are on the same network. Scan with your phone camera. If WeChat stalls, type the address under **Trouble connecting?** in your phone browser and enter the code. If it still fails, open **Settings → Diagnostics**.

**Do I need to scan every time?** If you chose to remember your device, run AirSend on the same network and open the bookmark in the same browser. To pair again after switching networks or browsers, or when access expires, click **Connect phone** on your PC.

**How much can I send at once?** Paste up to 10 photos or save up to 20 originals (64 MB max per photo). For larger photos, use **Files** to send up to 10 files (1 GB max per file). Keep the phone page open during transfers. If a transfer stops, check the inbox before retrying.

**Does closing the PC browser stop AirSend?** AirSend keeps running in the background. Double-click the program to reopen the page, or choose **Quit AirSend** from the Windows system tray to stop it.

**How do I update?** Wait for transfers to finish and quit AirSend. Run the new installer, or back up the portable app and extract the new version to the same folder. Reopen AirSend, check the version in **Settings**, and refresh the page on your phone.

Use the globe icon to choose English or Simplified Chinese on each device. The [user guide](docs/usage.en.md) also covers locking a window, restoring recent text, and managing devices.

## Releases and development

- **Development** — **Code → Download ZIP** contains only the source. [Contribute, build and test](CONTRIBUTING.md#contributing-to-airsend)
- **Verification** — The app is unsigned. In PowerShell, run `Get-FileHash .\AirSend-Portable.zip` or `Get-FileHash .\AirSend-Setup.exe`. Compare it with the matching entry in `SHA256SUMS.txt` from the same release. If they differ, do not run the file. Keep Windows security protections enabled.
- **Roadmap** — v0.3 is in private beta. We plan to add PC-to-phone transfers in v0.5 and explore transfers between phones, Windows, and Mac in v1.0. [Beta checklist (Chinese)](docs/beta.md)

When reporting a problem, include the AirSend version, phone OS and browser, Windows app, steps, and what happened. Hide QR codes, pairing codes, addresses, and personal information in screenshots. [Security and privacy](docs/security.en.md)

AirSend is available under the [MIT license](LICENSE). Copyright © 2026 AirSend contributors. See [third-party notices](THIRD-PARTY.txt).
