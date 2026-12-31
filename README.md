# Status Studio

[Buka aplikasi](https://alexkassim87.github.io/status-studio/) di Safari atau Chrome terkini. Tiada akaun atau Codespace diperlukan. Video diproses dalam pelayar melalui WebCodecs dan [Mediabunny](https://mediabunny.dev/) (MPL-2.0), dimuatkan daripada CDN ketika eksport. Tiada video dihantar ke GitHub oleh aplikasi.

1. Pilih MP4 atau MOV sehingga 150 MiB. Cuba klip SDR H.264 dan AAC dahulu.
2. Mulakan dengan 720 × 1280, 30 FPS dan kualiti Tinggi. Video penuh mengekalkan bingkai asal dengan ruang kosong. Potong 9:16 memenuhi skrin dengan memotong tepi.
3. Jika perlu tetapkan masa mula dan tamat dalam saat. Pratonton sumber memainkan klip asal. Semak klip akhir selepas Jana MP4.
4. Pilih WhatsApp dalam menu kongsi kemudian pilih chat sendiri atau Status saya. Jika pilihan tiada, muat turun dan simpan ke Foto. WhatsApp boleh mengekod semula video.

FPS tinggi boleh mengulang bingkai. Kadar bit ialah sasaran. Sokongan HEVC, HDR, AAC dan H.264 bergantung pada peranti. Biarkan tab aktif. Jika kehabisan memori, pendekkan klip dan kurangkan resolusi.

## Pembangunan

GitHub Pages menggunakan index.html pada main. Untuk ujian setempat jalankan `python3 -m http.server 8080 --bind 127.0.0.1` dan buka http://127.0.0.1:8080. server.py ialah API FFmpeg lama untuk kegunaan setempat sahaja dan tidak digunakan oleh laman awam.
