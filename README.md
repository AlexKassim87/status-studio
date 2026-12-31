# Status Studio

[Open Status Studio](https://alexkassim87.github.io/status-studio/) in a recent Safari or Chrome browser. No account or server is required.

1. Choose an MP4 or MOV up to 150 MiB. SDR H.264 with AAC audio is a good starting point.
2. Start with 720 × 1280, 30 FPS and High quality. Fit video keeps the full frame. Crop to 9:16 fills the screen by cropping the edges.
3. Optionally trim in seconds or mute the audio. Choose Optimize for Status for a 720p30 full-frame export or Export custom MP4 for manual settings. For videos longer than 30 seconds, select individual clips and export each separately, then review the finished clip.
4. Use either share button, select WhatsApp and choose yourself or My Status. If unavailable, download and save to Photos first. WhatsApp may compress the video again.

## Message yourself without re-encoding

Open **WhatsApp · Keep original & message myself**. Enter your own international number to open a wa.me chat. The number is sent to WhatsApp only when opening the link. Verify the chat and attach your original as a Document. This shortcut does not link an account or attach files automatically. WhatsApp Status can still re-encode the video.

## How it works

GitHub Pages serves index.html. Browser WebCodecs and [Mediabunny](https://mediabunny.dev/) (MPL-2.0, loaded from a CDN) encode the video locally. The app does not upload your video. Codec support and memory limits vary by device. Keep the tab open and try shorter clips if needed.

Go compiled to WebAssembly reads the exported MP4 sample description and timing tables. Verified means the stored dimensions match and average FPS differs by less than 0.05. This checks the local export only. It does not verify every frame interval or audio. Higher FPS can duplicate frames. Bitrate is a target.

## Development

Build with Go 1.27.5 from the repository root:

```sh
GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o verify.wasm verify.go
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" .
cp "$(go env GOROOT)/LICENSE" GO-LICENSE.txt
python3 -m http.server 8080 --bind 127.0.0.1
```

Open http://127.0.0.1:8080. Commit the compiled module and matching Go runtime with source changes. The legacy server.py FFmpeg API is separate from the public app.
