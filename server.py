from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from tempfile import TemporaryDirectory
from threading import Lock
import subprocess, shutil, re

busy = Lock()

class Studio(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path != '/':
            return self.send_error(404)
        self.send_response(200)
        self.send_header('Content-Type','text/html; charset=utf-8')
        self.end_headers()
        self.wfile.write(Path(__file__).with_name('index.html').read_bytes())

    def do_POST(self):
        args = re.fullmatch('/export/(540|720|1080)/(24|25|30|50|60)/(18|21|24)',self.path)
        size = self.headers.get('Content-Length','')
        if not args or self.headers.get('X-Studio') != '1':
            return self.send_error(400)
        if not size.isdecimal() or not 0 < int(size) <= 150*1024**2:
            return self.send_error(413)
        if not busy.acquire(False):
            return self.send_error(429)
        try:
            with TemporaryDirectory() as folder:
                src, dst = Path(folder)/'input', Path(folder)/'status.mp4'
                self.connection.settimeout(120)
                with src.open('wb') as f:
                    left = int(size)
                    while left:
                        part = self.rfile.read(min(left,1048576))
                        if not part:
                            return
                        f.write(part)
                        left -= len(part)
                w,fps,q = args.groups()
                h = int(w)*16//9
                vf = (f'fps={fps},scale={w}:{h}:force_original_aspect_ratio=decrease:'
                      f'force_divisible_by=2,pad={w}:{h}:(ow-iw)/2:(oh-ih)/2,setsar=1')
                try:
                    subprocess.run(['ffmpeg','-nostdin','-v','error','-protocol_whitelist','file',
                        '-f','mov','-i',str(src),'-map','0:v:0','-map','0:a:0?',
                        '-map_metadata','-1','-map_chapters','-1','-vf',vf,'-c:v','libx264',
                        '-preset','veryfast','-threads','4','-crf',q,'-pix_fmt','yuv420p',
                        '-c:a','aac','-ac','2','-b:a','160k','-movflags','+faststart',str(dst)],
                        timeout=600,check=True)
                except (subprocess.SubprocessError,OSError):
                    return self.send_error(422)
                self.send_response(200)
                self.send_header('Content-Type','video/mp4')
                self.send_header('Cache-Control','no-store')
                self.send_header('Content-Length',str(dst.stat().st_size))
                self.end_headers()
                with dst.open('rb') as f:
                    shutil.copyfileobj(f,self.wfile)
        finally:
            busy.release()

if __name__ == '__main__':
    if not shutil.which('ffmpeg'):
        raise SystemExit('Pasang FFmpeg dahulu.')
    print('http://127.0.0.1:8000',flush=True)
    ThreadingHTTPServer(('127.0.0.1',8000),Studio).serve_forever()
