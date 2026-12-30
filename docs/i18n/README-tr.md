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
Türkçe |
<a href="README-id.md">Bahasa Indonesia</a> |
<a href="README-ko.md">한국어</a>
</p>

&nbsp;

<p align="center">
<img src="../../web/public/favicon.svg" width="64" height="64" alt="diffgrip">
</p>

<h1 align="center">diffgrip</h1>

**diffgrip**, siz ve yapay zekâ ajanlarınız için çoklu depo destekli bir diff görüntüleyicisidir.

<p align="center">
<img src="../../screenshot/diffgrip-screenshot.png" alt="ekran görüntüsü" />
</p>

* Hafif, yerel, tarayıcı tabanlı arayüz
* Her görev için bir sekme; birden fazla görevde paralel çalışabilirsiniz
* Yapay zekâ ajanları MCP üzerinden her görev için bir oturum oluşturur

## diffgrip kurulumu

Arşivi indirin ve **diffgrip** ikili dosyasını `PATH` üzerindeki bir dizine koyun, yeter.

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

## Başlatma

**diffgrip** komutunu çalıştırın, tarayıcınızda açılır.

```sh
diffgrip
```

Orada istediğiniz depoları ekleyin. **diffgrip**'i durdurmak için terminalde `Ctrl+C` tuşlarına basın.

| Seçenek        |                                                                               |
|----------------|-------------------------------------------------------------------------------|
| `--port N`     | Sayfa için başka bir port kullanır. Varsayılan 4999 veya sonraki boş porttur. |
| `--port-mcp N` | MCP sunucusu için başka bir port kullanır. Varsayılan 9949'dur.               |
| `--no-open`    | Tarayıcıyı açmaz.                                                             |
| `--version`    | Sürümü gösterir.                                                              |

Tüm komutlar ve seçenekler için `diffgrip help` komutunu çalıştırın.

## Komut satırından oturum oluşturma

```sh
# Geçerli dizini depo olarak ekle ve başlat
diffgrip .

# İki depo ve oturum için bir ad
diffgrip --name "Login fix" ./api-repo ./web-repo
```

| Seçenek       |                                                     |
|---------------|-----------------------------------------------------|
| `--name NAME` | Oturumun adı. Varsayılan, oturumun kimliğidir (ID). |
| `--no-open`   | Yalnızca oturumu ekler. Tarayıcıyı açmaz.           |

## Yapay zekâ ajanı bağlama

MCP sunucusu: `http://127.0.0.1:9949/mcp`

Claude Code için:

```sh
claude mcp add --transport http --scope user diffgrip http://127.0.0.1:9949/mcp
```

Ardından ajanınıza şunu söyleyin:

> "Tüm değişikliklerini diffgrip'te göster."

Ajan tüm değişikliklerini tek bir diffgrip oturumunda toplar ve size bağlantıyı verir.

> "diffgrip'teki yorumlarımı ele al."

Ajan **diffgrip** içindeki yorumlarınızı okur ve kodu buna göre günceller.

| MCP aracı          |                                                                                                     |
|--------------------|-----------------------------------------------------------------------------------------------------|
| `list_sessions`    | Oturumları ve depolarını, çözülmemiş yorum sayısıyla birlikte listeler.                             |
| `create_session`   | Ajanın değiştirdiği depolarla bir oturum ekler ve sizin için bağlantısını alır. Ad isteğe bağlıdır. |
| `list_comments`    | Bir oturumdaki veya oturumun depolarından birindeki çözülmemiş yorumları okur.                      |
| `resolve_comments` | Yorumları çözüldü olarak işaretler. Açık sayfa hemen güncellenir.                                   |

Ajan, yorumlarınızı veya oturumlarınızı asla düzenlemez ya da silmez.

## Eski yorumları temizleme

```sh
diffgrip prune
```

Tamamlanmış dalların ve kaldırılmış oturumların yorumlarını, çözülmemiş olanlar dahil siler.

----------

## diffgrip'i derleme

Git, Go 1.27 veya üzeri, Node.js 22.12 veya üzeri ve Make gerekir.

```sh
git clone https://github.com/bayashi/diffgrip.git
cd diffgrip
make build
```

| make komutu |                                                                                                                                                          |
|-------------|----------------------------------------------------------------------------------------------------------------------------------------------------------|
| `dev`       | Uygulamayı http://127.0.0.1:4999 adresinde hot reload ile başlatır. Go kodunu değiştirdiğinizde sunucuyu da yeniden başlatır. API 9994 portunu kullanır. |
| `run`       | `make dev` ile aynıdır, ayrıca sayfayı açar.                                                                                                             |
| `mock`      | Yalnızca arayüzü örnek verilerle http://127.0.0.1:5174 adresinde başlatır.                                                                               |
| `test`      | Go denetimlerini ve testlerini çalıştırır.                                                                                                               |
| `build`     | İkili dosyayı derler.                                                                                                                                    |

----------

## Lisans

[The Artistic License 2.0](../../LICENSE)

## Yazar

Dai Okabayashi: https://github.com/bayashi
