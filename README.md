[![Status Studio — Trim, frame and verify vertical video](studio.svg)](https://alexkassim87.github.io/status-studio/)

<p align="center">
  <strong><a href="https://alexkassim87.github.io/status-studio/">Open Status Studio ↗</a></strong> &nbsp; · &nbsp;
  <a href="#quick-start">Quick start</a> &nbsp; · &nbsp;
  <a href="#export-checks">Export checks</a> &nbsp; · &nbsp;
  <a href="#development">Development</a>
</p>

Prepare a vertical MP4 for WhatsApp Status in your browser. Your video stays on your device while you edit it. No account or installation required.

## Quick start

Choose an MP4 or MOV up to **150 MiB**. For the widest compatibility, start with SDR video encoded as H.264 with AAC audio.

| I want to… | Choose | Result |
| --- | --- | --- |
| Prepare a quick Status | **Optimize for Status** | 720 × 1280 at 30 FPS, high quality, full frame |
| Fill the screen | **Crop to 9:16** → **Export custom MP4** | Center crop that removes the outer edges |
| Split a longer video | **30-second clips** | Pick and export one segment at a time |
| Keep the original | **Save original to Files** | A copy without re-encoding |

For a custom export, choose a width of **540, 720 or 1080 pixels** and **24, 25, 30, 50 or 60 FPS**. Use **Trim & audio** to set the time range or mute the clip. Higher frame rates can duplicate frames.

### Share on WhatsApp

- **My Status** — Tap **Share to Status**, choose WhatsApp, then select My Status. If it’s missing, save the MP4 to Photos and post it from Updates.
- **Your own chat** — Expand **Keep original & message myself**. Enter your number with its country code and open the chat. Check the recipient, then attach the original as a **Document**. The shortcut sends the number to WhatsApp when opened and leaves attachment selection to you.

> WhatsApp may compress Status videos again. The app verifies the file you export before sharing.

## Optional linked-device companion

**Private Codespace or desktop · experimental · unofficial.** [Run the local companion](COMPANION.md) to send an MP4 as a document to your own WhatsApp chat. The public site never hosts a pairing code. Linking grants account access to the desktop client. Read the security and unlinking steps before pairing. The companion cannot post a Status or send to other accounts.

## Export checks

[WebCodecs and Mediabunny](index.html) encode the video locally. The [Go verifier](verify.go), compiled to WebAssembly, reads the MP4 sample description and timing tables. **Verified** means the dimensions match and the average frame rate is within 0.05 FPS of the requested value.

| Test clip | Dimensions | Frames | Average FPS |
| --- | --- | ---: | ---: |
| One-second export with audio | 720 × 1280 | 30 | 30 |
| One-second export with audio | 1080 × 1920 | 60 | 60 |

FFprobe confirmed both results. These checks cover dimensions and average frame rate, not individual frame intervals or audio quality.

<details>
<summary><strong>Troubleshooting</strong></summary>

- **Export stalled?** Keep the tab open, shorten the clip and try 720p at 30 FPS.
- **Unsupported video?** Try a recent Safari or Chrome browser with an H.264 MP4. Codec support varies by device.
- **Share menu unavailable?** Download the MP4 and open WhatsApp manually.

</details>

## Development

GitHub Pages serves the app from the root of the main branch. The browser loads [Mediabunny](https://mediabunny.dev/) from a CDN. The checked-in WebAssembly module lets you run the app locally without compiling Go.

```sh
git clone https://github.com/AlexKassim87/status-studio.git
cd status-studio
python3 -m http.server 8080 --bind 127.0.0.1
```

Open [localhost:8080](http://127.0.0.1:8080). The legacy FFmpeg API in server.py is separate from the public app.

<details>
<summary><strong>Rebuild the verifier with Go 1.27.5</strong></summary>

```sh
GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o verify.wasm verify.go
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" .
cp "$(go env GOROOT)/LICENSE" GO-LICENSE.txt
```

Commit the module and matching Go runtime alongside source changes.

</details>

---

Built by [Alex Kassim](https://github.com/AlexKassim87) · Independent project, unaffiliated with WhatsApp.
