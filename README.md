# Status Studio

Alat peribadi untuk menyediakan video WhatsApp Status. Gunakan klip SDR milik sendiri. Had input 150 MiB. Gunakan klip pendek supaya telefon mempunyai memori yang mencukupi.

## Komputer
Pasang Python 3.10+ dan FFmpeg dengan libx264 dalam PATH. Jalankan `python server.py` atau `python3 server.py` dari folder projek. Buka http://127.0.0.1:8000 pada komputer yang sama.

## iPhone melalui GitHub Codespaces
Letakkan fail projek di akar repo. Buka Codespace, tunggu pemasangan FFmpeg selesai dan jalankan `python3 server.py`. Dalam Ports, forward port 8000 secara Private dan buka alamat HTTPS dalam Safari dengan akaun GitHub sama. Video dimuat naik ke Codespace untuk diproses dan fail sementara dibuang selepas permintaan selesai. Hentikan Codespace selepas digunakan. Penggunaan tertakluk kepada kuota akaun. Jangan dedahkan pelayan kepada umum. GitHub Pages sahaja tidak menjalankan Python.

## Eksport
Pilih MP4/MOV dan lebar 540, 720 atau 1080 piksel. Tinggi mengikut nisbah 9:16. Cuba 720, 30 FPS, CRF 21 dahulu. CRF rendah biasanya menghasilkan fail lebih besar. FPS lebih tinggi boleh mengulang bingkai. Video melintang mendapat ruang hitam. HDR mungkin berubah warna.

Tekan Jana MP4. Kedua-dua butang menggunakan menu kongsi sistem. Pilih WhatsApp kemudian nama sendiri atau Status saya secara manual. Jika tiada pilihan status, simpan ke Foto dan pilih dalam Kemas Kini. WhatsApp boleh mengekod semula fail. Untuk menyimpan salinan asal dalam chat, lampirkan MP4 sebagai dokumen.
