# AirSend for Windows

Use your phone’s keyboard to type or dictate into a Windows app, paste pictures, or save files. Your phone only needs a browser. Share text, photos and files in either direction with a Windows x64 PC.

[简体中文](usage.md) · [Security and privacy](security.en.md) · [Back to AirSend](../README.en.md)

## Start on the PC

Use a trusted home network. The default connection is unencrypted. Avoid public Wi-Fi and sensitive content. AirSend is unsigned. Check the source and compare your download with the matching SHA256SUMS.txt before opening it. Keep Windows security protections enabled.

- **Try it once** — Extract `AirSend-Portable.zip`, then run `轻送 AirSend.exe`.
- **Use it every day** — Run `AirSend-Setup.exe`. The desktop shortcut and starting at sign-in are optional.

AirSend stays in the system tray after you close the browser tab. Double-click the program to reopen its controls. Use the globe menu to choose English on each device.

## Connect your phone

1. Connect the phone and PC to the same home network. Ethernet on the same router also works.
2. Scan the QR code on your PC with your phone camera or WeChat. You can also open the displayed address and enter the eight-digit pairing code.
3. Check the network name and compare the four digits on both screens. Click **Allow pairing** on your PC only for a request you started. The QR code refreshes every five minutes and after a request. Approve within two minutes.
4. Bookmark the phone page. To reconnect on the same network for up to 90 days, select the remember option during pairing. Temporary access lasts up to eight hours and ends on exit or when the receiver detects a network change. If the network cannot be identified, only temporary access is available.

## Send from the PC

1. Keep AirSend open on the paired phone. Reload after upgrading. If more than one phone is online, choose the recipient.
2. Type, paste screenshots or drag files into **Send to phone**. Add up to 10 attachments totaling 1 GB per batch. Click **Send** or press Ctrl + Enter.
3. Open the notification or inbox on your phone. Tap **Copy text**. If blocked, touch and hold the text to copy it. To save a photo, touch and hold the image and choose the save option. For a batch of photos, tap **Done saving** afterwards. Tap **Done** after manually copying a text-only message. Download originals individually or choose **Download as ZIP**. Safari downloads go to **Files → Downloads** on iPhone, not Photos. On other phones, check Downloads in the file manager.

Send one batch at a time. Closing the panel lets you return later. Declining ends the share. Pending items expire after 10 minutes. Retry interrupted downloads from the beginning, or resend if the share ended. Withdrawal cannot erase saved copies.

## Try it in Notepad

Click in a blank document. On your phone, tap the text box and dictate a sentence using the microphone on your keyboard. Review the text and check the app name. Tap **Paste on PC**. Check the document before trying again. AirSend requests a paste without pressing Enter and cannot confirm that the app accepted it.

Tap the open padlock to lock the destination window. Switching away blocks direct paste. The tab and cursor inside that window can still change. Avoid password fields, terminals and payment pages.

**Copy to PC** replaces the Windows clipboard with text, a link or one image. Press **Ctrl + V** on the PC when ready. To bring content from the phone clipboard into the text box, press and hold the field and choose **Paste**. The **Recent text** menu holds up to five sent entries in the current tab. Tap one to restore it.

## Photos and files

- **Paste** — Choose **Photos**, arrange up to 10 pictures and optionally type a caption. **Paste both** pastes pictures in order, followed by the text. The target must support images. Check for partial results before retrying. Pasting does not save a copy in the inbox. After a successful copy or paste, photos leave the editor and unsent text stays.
- **Send original** — Select up to 20 photos, each up to 64 MB. Pasting into apps can resize large images or change metadata. Send original preserves the exact bytes supplied by the browser. Even if your browser cannot preview a photo, you may still be able to save it.
- For one photo, **Copy to PC** lets you press **Ctrl + V** in a chat or document to paste the image, or in a folder to paste the original file. Paste within 24 hours. Only **Send original** saves the photo in the inbox.
- **Files** — Choose up to 10 files, each up to 1 GB, then tap **Send to PC**. Use this for larger photos, too. Keep the page open. Cancelling keeps completed files. Retry incomplete files from the beginning.
- **Open inbox** — The home screen shows up to three recent files. Click a file to locate it. If Explorer stays in the background, click its taskbar icon. Duplicate names are numbered and some risky extensions get a `.blocked` suffix. Files are never opened automatically. Changing the folder in **Settings** leaves old files where they are.

## Reconnect, update or remove

- **Scan fails** — Scan with your phone camera. If WeChat stalls, type the address under **Trouble connecting?** in your phone browser and enter the code. Check **Settings → Diagnostics**. Guest Wi-Fi, client isolation, a proxy or a firewall may block the connection. Do not expose the receiver to the internet.
- **Bookmark fails** — Open **Connect phone** and scan again. A new address, browser or home screen shortcut may use separate storage. If a transfer was interrupted, check the inbox or target app before repeating it.
- **Update** — **Check for updates** looks for public stable releases only. Get beta updates from [GitHub Releases](https://github.com/Echogithu/AirSend/releases). Wait for transfers to finish, quit from the tray, run the installer or replace the portable files, then check the version in **Settings** and reload the phone page. Preserve any custom launch options.
- **Stop** — Pause receiving for this session or use **Quit AirSend** to stop listening. Select a device under **My devices** to revoke it. Before retiring the PC, back up the inbox, turn off startup and unpair all devices. Uninstall via Windows Installed apps or remove the portable program after quitting. Settings, saved pairings and received files remain on the PC.
