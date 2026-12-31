//go:build !js

// Status Studio private desktop companion. Only sends to the linked account.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	_ "github.com/mattn/go-sqlite3"
	qr "github.com/skip2/go-qrcode"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"google.golang.org/protobuf/proto"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const host = "127.0.0.1:8791"

var origin = "http://" + host
var forwarded string

var pair struct {
	sync.Mutex
	image []byte
}
var sending sync.Mutex

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
func main() {
	if os.Getenv("CODESPACES") == "true" {
		name := os.Getenv("CODESPACE_NAME")
		if name == "" {
			log.Fatal("Missing Codespace name")
		}
		forwarded = name + "-8791.app.github.dev"
		origin = "https://" + forwarded
	}
	dir, err := os.UserConfigDir()
	must(err)
	dir = filepath.Join(dir, "status-studio")
	must(os.MkdirAll(dir, 0700))
	must(os.Chdir(dir))
	ctx := context.Background()
	db, err := sqlstore.New(ctx, "sqlite3", "file:linked.db?_foreign_keys=on", nil)
	must(err)
	defer db.Close()
	device, err := db.GetFirstDevice(ctx)
	must(err)
	client := whatsmeow.NewClient(device, nil)
	defer client.Disconnect()
	key := make([]byte, 32)
	_, err = rand.Read(key)
	must(err)
	token := hex.EncodeToString(key)
	handler := localHandler(client, token)
	if device.ID == nil {
		codes, err := client.GetQRChannel(ctx)
		must(err)
		go func() {
			for ev := range codes {
				pair.Lock()
				pair.image = nil
				if ev.Event == "code" {
					pair.image, _ = qr.Encode(ev.Code, qr.Medium, 320)
				}
				pair.Unlock()
				if ev.Event == "timeout" && forwarded != "" {
					os.Exit(75)
				}
			}
		}()
	}
	must(client.Connect())
	fmt.Println("Open", origin, "in your desktop browser. Ctrl+C stops the companion.")
	server := http.Server{Addr: host, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 3 * time.Minute, WriteTimeout: 5 * time.Minute}
	must(server.ListenAndServe())
}

const page = `<!doctype html><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="token" content="%s"><title>Status Studio · Private companion</title>
<style>body{background:#0e1926;color:#eee;font:17px/1.5 system-ui;margin:6vh auto;padding:24px;max-width:560px}button,input{font:inherit;padding:12px;max-width:90vw}button{background:#97f1c2;border:0;border-radius:10px}button:disabled{opacity:.4}a,b{color:#97f1c2}img{max-width:80vw}</style>
<b>STATUS STUDIO / PRIVATE</b><h1>Message yourself</h1>
<p>Unofficial WhatsApp companion. Linking grants the host account access. In Codespaces, keep port 8791 private. Session keys are stored on that host. Never share this QR.</p>
<div id="pair"><p>On your phone, open WhatsApp → Linked devices → Link a device. Restart the companion if pairing expires.</p><img hidden alt="Private WhatsApp pairing code"></div>
<p id="state">Connecting…</p>
<a href="https://alexkassim87.github.io/status-studio/" target="_blank" rel="noopener noreferrer">Open video editor ↗</a>
<p>Select a downloaded MP4 or your original MP4. Only your linked account receives the document. This does not publish a Status.</p>
<input type="file" accept=".mp4"><p><button disabled>Send document to myself</button></p>
<p role="status"></p><script src="/app.js"></script>`
const script = `const $=s=>document.querySelector(s), img=$('img'), file=$('input'), send=$('button'), msg=$('[role=status]')
let linked=false,busy=false
function update(){send.disabled=busy||!linked||!file.files.length}
async function poll(){
try{
 const res=await fetch('/pair')
 linked=res.status===204
 $('#pair').hidden=linked
 $('#state').textContent=linked?'WhatsApp linked':'Waiting for WhatsApp…'
 URL.revokeObjectURL(img.src);img.hidden=res.status!==200
 if(!img.hidden)img.src=URL.createObjectURL(await res.blob())
}catch{linked=false;$('#state').textContent='Companion offline';img.hidden=true}
update();setTimeout(poll,3000)
}
file.onchange=()=>{msg.textContent='';update()}
send.onclick=async()=>{
const f=file.files[0]
if(!f||!confirm('Send '+f.name+' to your own WhatsApp chat as a document?'))return
busy=true;file.disabled=true;update();msg.textContent='Sending…'
try{
 const r=await fetch('/self',{method:'POST',headers:{'X-Studio':$('[name=token]').content},body:f})
 msg.textContent=await r.text()
 if(r.ok)file.value=''
}catch{msg.textContent='Check your chat before retrying.'}
finally{busy=false;file.disabled=false;update()}
}
poll()`

func localHandler(client *whatsmeow.Client, token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob:; frame-ancestors 'none'; style-src 'unsafe-inline'; script-src 'self'; form-action 'none'")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		if (r.Host != host && (forwarded == "" || r.Host != forwarded) && (forwarded == "" || r.Host != "localhost:8791")) || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != origin) {
			http.Error(w, "Local access only", 403)
			return
		}
		switch r.Method + " " + r.URL.Path {
		case "GET /":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprintf(w, page, token)
		case "GET /app.js":
			w.Header().Set("Content-Type", "application/javascript")
			io.WriteString(w, script)
		case "GET /pair":
			if client.IsLoggedIn() {
				w.WriteHeader(204)
				return
			}
			pair.Lock()
			defer pair.Unlock()
			if len(pair.image) == 0 {
				w.WriteHeader(202)
				return
			}
			w.Header().Set("Content-Type", "image/png")
			w.Write(pair.image)
		case "POST /self":
			if r.Header.Get("Origin") != origin || r.Header.Get("X-Studio") != token {
				http.Error(w, "Refresh the page.", 403)
				return
			}
			if !sending.TryLock() {
				http.Error(w, "Already sending.", 409)
				return
			}
			defer sending.Unlock()
			if !client.IsLoggedIn() || client.Store.ID == nil {
				http.Error(w, "Link WhatsApp first.", 409)
				return
			}
			self := client.Store.ID.ToNonAD()
			if r.ContentLength < 12 || r.ContentLength > 150<<20 {
				http.Error(w, "Choose an MP4 up to 150 MiB.", 413)
				return
			}
			data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 150<<20))
			if err != nil || len(data) < 12 || string(data[4:8]) != "ftyp" {
				http.Error(w, "Invalid MP4 header.", 400)
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
			defer cancel()
			u, err := client.Upload(ctx, data, whatsmeow.MediaDocument)
			if err != nil {
				http.Error(w, "Upload failed. Check your connection.", 502)
				return
			}
			name := "Status-Studio.mp4"
			doc := &waE2E.DocumentMessage{URL: &u.URL, DirectPath: &u.DirectPath, MediaKey: u.MediaKey, FileEncSHA256: u.FileEncSHA256, FileSHA256: u.FileSHA256, FileLength: proto.Uint64(uint64(len(data))), Mimetype: proto.String("video/mp4"), FileName: &name, Title: &name}
			_, err = client.SendMessage(ctx, self, &waE2E.Message{DocumentMessage: doc})
			if err != nil {
				http.Error(w, "No confirmation. Check your chat before retrying.", 502)
				return
			}
			io.WriteString(w, "Sent as a document. Open your own chat to check it.")
		default:
			http.NotFound(w, r)
		}
	})
}
