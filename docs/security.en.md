# AirSend security and privacy

[简体中文](../SECURITY.md) · [User guide](usage.en.md)

## Where to use AirSend

**Use a trusted private network only.** The default HTTP connection is unencrypted. Pairing controls access but cannot prevent traffic from being read or altered on the network. Do not use public Wi-Fi, forward ports to the internet, or send secrets.

- The phone page listens on the selected LAN interface even if Windows labels it public. AirSend does not change Windows network categories or firewall settings. Closing the browser tab leaves the receiver running. Choose **Quit AirSend** before leaving a trusted network.
- Approve only requests you started and compare the four digits on both devices. A paired browser can see the PC name and active app, paste, replace the clipboard and save files. Revoke lost or borrowed devices under **My devices**. Use **Settings → Unpair all devices** if unsure.
- Remembered access is scoped to a Windows network identifier and IPv4 subnet, for up to 90 days. Without an identifier, only temporary access is available. Temporary grants stay in memory for up to eight hours and end on exit or listener restart. Network checks run about once a second. A change may be missed, especially if the identifier is unavailable and the address stays the same.
- The lock follows a window. It cannot guarantee the same tab, field or cursor. Avoid password fields, terminals, privileged apps and payment pages. Direct paste temporarily uses the clipboard. **Copy to PC** replaces it. Only open files you trust.

## What stays on your devices

Outgoing text stays in memory. Attachments use exclusive temporary files in the data directory, deleted by Windows on close. Only the selected paired browser can open the batch. Pending shares expire after ten minutes. Active downloads may finish. Completion, withdrawal, decline, revocation or a detected network change ends sharing. Copies already obtained cannot be recalled. Pausing incoming transfers does not cancel outgoing shares.

| Location | Data and controls |
| --- | --- |
| Phone browser | Pairing cookie, preferences, onboarding state, draft and up to five recent sent texts in the tab. Use **Recent text → Clear history**. Revoke the device on the PC before clearing site data. |
| Windows data folder | Usually `%LOCALAPPDATA%\AirSend`. Older installations may use `%LOCALAPPDATA%\VoiceDrop`. `devices.json` stores grant and network digests and expiration times. `settings.json` stores preferences, device names and legacy network information. The optional HTTPS file `receiver.pem` contains a private key. Do not share these files. |
| Photo clipboard | **Copy to PC** caches the original in `Clipboard` under the data folder for folder pastes. AirSend removes copies at least 24 hours old on startup and hourly while running. |
| Inbox | The default is `Inbox` in the data folder. **Open inbox** shows the current location. Changing folders or uninstalling does not remove received files. |

Before retiring a PC, back up the inbox, disable startup, unpair all devices and quit. Check the actual storage locations before removing remaining data.

AirSend has no telemetry. Dictation is handled by the phone keyboard. AirSend receives text. The keyboard and OS determine how voice is processed. **Check for updates** contacts GitHub for the latest public stable version, exposing the request IP. The request excludes your text, device labels and pairing data. Updates are not installed automatically.

## Report a security issue

Use **Security → Report a vulnerability** on [the project security page](https://github.com/Echogithu/AirSend/security) when available. Otherwise ask the person who shared the build for a private contact. If you only have access to public Issues, request a private contact without describing the problem.

Privately include the version, affected operation, expected and observed behavior, impact and a minimal reproduction with dummy data. Never post QR codes, pairing codes, addresses, certificates, browser cookies, actual files, test directories or unredacted screenshots.
