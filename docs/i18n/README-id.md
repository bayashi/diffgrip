<p align="center">
<a href="../../README.md">English</a> |
<a href="README-ja.md">日本語</a> |
<a href="README-zh.md">中文</a> |
<a href="README-hi.md">हिन्दी</a> |
<a href="README-ar.md">العربية</a> |
<a href="README-es.md">Español</a> |
<a href="README-fr.md">Français</a> |
<a href="README-pt.md">Português</a> |
<a href="README-de.md">Deutsch</a> |
<a href="README-tr.md">Türkçe</a> |
Bahasa Indonesia |
<a href="README-ko.md">한국어</a>
</p>

&nbsp;

<p align="center">
<img src="../../web/public/favicon.svg" width="64" height="64" alt="diffgrip">
</p>

<h1 align="center">diffgrip</h1>

**diffgrip** adalah penampil diff multi-repo untuk Anda dan agen AI Anda.

<p align="center">
<img src="../../screenshot/diffgrip-screenshot.png" alt="tangkapan layar" />
</p>

* UI ringan dan lokal di browser
* Satu tab per tugas, sehingga Anda bisa mengerjakan beberapa tugas secara paralel
* Agen AI membuat sesi untuk setiap tugas melalui MCP

## Instal diffgrip

Unduh arsipnya dan cukup letakkan biner **diffgrip** di `PATH` Anda.

### Linux (x86-64)

```sh
mkdir -p ~/.local/bin
curl -fL https://github.com/bayashi/diffgrip/releases/latest/download/diffgrip-linux-amd64.tar.gz | tar -xzf - -C ~/.local/bin diffgrip
```

### macOS (Apple silicon)

```sh
sudo mkdir -p /usr/local/bin
curl -fL https://github.com/bayashi/diffgrip/releases/latest/download/diffgrip-macos-arm64.tar.gz | sudo tar -xzof - -C /usr/local/bin diffgrip
```

### Windows (PowerShell)

```powershell
curl.exe -fL -o "$env:TEMP\diffgrip.zip" https://github.com/bayashi/diffgrip/releases/latest/download/diffgrip-windows-amd64.zip
tar.exe -xf "$env:TEMP\diffgrip.zip" -C "$env:LOCALAPPDATA\Microsoft\WindowsApps" diffgrip.exe
```

## Mulai

Jalankan **diffgrip**, dan **diffgrip** akan terbuka di browser Anda.

```sh
diffgrip
```

Tambahkan repositori apa pun di sana. Tekan `Ctrl+C` di terminal untuk menghentikan **diffgrip**.

| Opsi           |                                                                                 |
|----------------|---------------------------------------------------------------------------------|
| `--port N`     | Gunakan port lain untuk halaman. Default-nya 4999, atau port kosong berikutnya. |
| `--port-mcp N` | Gunakan port lain untuk server MCP. Default-nya 9949.                           |
| `--no-open`    | Jangan buka browser.                                                            |
| `--version`    | Tampilkan versi.                                                                |

Jalankan `diffgrip help` untuk melihat semua perintah dan opsi.

## Membuat sesi dari baris perintah

```sh
# Tambahkan direktori saat ini sebagai repositori dan mulai
diffgrip .

# Dua repositori, dengan nama untuk sesi
diffgrip --name "Login fix" ./api-repo ./web-repo
```

| Opsi          |                                            |
|---------------|--------------------------------------------|
| `--name NAME` | Nama sesi. Default-nya adalah ID sesi.     |
| `--no-open`   | Hanya tambahkan sesi. Jangan buka browser. |

## Menghubungkan agen AI

Server MCP di `http://127.0.0.1:9949/mcp`

Untuk Claude Code:

```sh
claude mcp add --transport http --scope user diffgrip http://127.0.0.1:9949/mcp
```

Lalu minta agen Anda:

> "Tampilkan semua perubahanmu di diffgrip."

Agen mengumpulkan semua perubahannya ke dalam satu sesi diffgrip dan memberi Anda tautannya.

> "Tindak lanjuti komentar saya di diffgrip."

Agen membaca komentar Anda di **diffgrip** dan memperbarui kode untuk menindaklanjutinya.

| Alat MCP           |                                                                                                                    |
|--------------------|--------------------------------------------------------------------------------------------------------------------|
| `list_sessions`    | Menampilkan daftar sesi dan repositorinya, beserta jumlah komentar yang belum diselesaikan.                        |
| `create_session`   | Menambahkan sesi dengan repositori yang diubah agen, dan mendapatkan tautannya untuk Anda. Nama bersifat opsional. |
| `list_comments`    | Membaca komentar yang belum diselesaikan di satu sesi, atau di salah satu repositorinya.                           |
| `resolve_comments` | Menandai komentar sebagai sudah diselesaikan. Halaman yang terbuka langsung diperbarui.                            |

Agen tidak pernah mengedit atau menghapus komentar maupun sesi Anda.

## Membersihkan komentar lama

```sh
diffgrip prune
```

Menghapus komentar dari branch yang sudah selesai dan sesi yang sudah dihapus, termasuk komentar yang belum diselesaikan.

----------

## Membangun diffgrip

Anda memerlukan Git, Go 1.27 atau lebih baru, Node.js 22.12 atau lebih baru, dan Make.

```sh
git clone https://github.com/bayashi/diffgrip.git
cd diffgrip
make build
```

| Perintah make |                                                                                                                                                   |
|---------------|---------------------------------------------------------------------------------------------------------------------------------------------------|
| `dev`         | Menjalankan aplikasi di http://127.0.0.1:4999 dengan hot reload. Server juga dimulai ulang saat Anda mengubah kode Go. API menggunakan port 9994. |
| `run`         | Sama seperti `make dev`, dan membuka halamannya.                                                                                                  |
| `mock`        | Hanya menjalankan UI dengan data contoh di http://127.0.0.1:5174.                                                                                 |
| `test`        | Menjalankan pemeriksaan dan pengujian Go.                                                                                                         |
| `build`       | Membangun biner.                                                                                                                                  |

----------

## Lisensi

[The Artistic License 2.0](../../LICENSE)

## Pembuat

Dai Okabayashi: https://github.com/bayashi
