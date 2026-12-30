<p align="center">
<a href="../../README.md">English</a> |
<a href="README-ja.md">日本語</a> |
<a href="README-zh.md">中文</a> |
हिन्दी |
<a href="README-ar.md">العربية</a> |
<a href="README-es.md">Español</a> |
<a href="README-fr.md">Français</a> |
<a href="README-pt.md">Português</a> |
<a href="README-de.md">Deutsch</a> |
<a href="README-tr.md">Türkçe</a> |
<a href="README-id.md">Bahasa Indonesia</a> |
<a href="README-ko.md">한국어</a>
</p>

&nbsp;

<p align="center">
<img src="../../web/public/favicon.svg" width="64" height="64" alt="diffgrip">
</p>

<h1 align="center">diffgrip</h1>

**diffgrip** आपके और आपके AI एजेंट के लिए एक multi-repo diff viewer है।

<p align="center">
<img src="../../screenshot/diffgrip-screenshot.png" alt="स्क्रीनशॉट" />
</p>

* हल्का, लोकल, ब्राउज़र में चलने वाला UI
* हर काम के लिए एक टैब, ताकि आप कई काम साथ-साथ कर सकें
* AI एजेंट MCP के ज़रिए हर काम के लिए एक सेशन बनाते हैं

## इंस्टॉल करें

आर्काइव डाउनलोड करें और **diffgrip** बाइनरी को बस अपने `PATH` की किसी डायरेक्टरी में रख दें।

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

## शुरू करें

**diffgrip** चलाएँ, और यह आपके ब्राउज़र में खुल जाएगा।

```sh
diffgrip
```

वहाँ कोई भी रिपॉज़िटरी जोड़ें। **diffgrip** को रोकने के लिए टर्मिनल में `Ctrl+C` दबाएँ।

| विकल्प          |                                                                 |
|----------------|-----------------------------------------------------------------|
| `--port N`     | पेज के लिए दूसरा पोर्ट इस्तेमाल करें। डिफ़ॉल्ट 4999 है, या अगला खाली पोर्ट। |
| `--port-mcp N` | MCP सर्वर के लिए दूसरा पोर्ट इस्तेमाल करें। डिफ़ॉल्ट 9949 है।              |
| `--no-open`    | ब्राउज़र न खोलें।                                                   |
| `--version`    | वर्शन दिखाएँ।                                                     |

सभी कमांड और विकल्प देखने के लिए `diffgrip help` चलाएँ।

## कमांड लाइन से सेशन बनाएँ

```sh
# मौजूदा डायरेक्टरी को रिपॉज़िटरी के रूप में जोड़ें और शुरू करें
diffgrip .

# दो रिपॉज़िटरी, सेशन के नाम के साथ
diffgrip --name "Login fix" ./api-repo ./web-repo
```

| विकल्प         |                               |
|---------------|-------------------------------|
| `--name NAME` | सेशन का नाम। डिफ़ॉल्ट उसकी ID है। |
| `--no-open`   | सिर्फ़ सेशन जोड़ें। ब्राउज़र न खोलें।   |

## AI एजेंट को जोड़ें

MCP सर्वर: `http://127.0.0.1:9949/mcp`

Claude Code के लिए:

```sh
claude mcp add --transport http --scope user diffgrip http://127.0.0.1:9949/mcp
```

फिर अपने एजेंट से कहें,

> "अपने सभी बदलाव diffgrip में दिखाओ।"

एजेंट अपने सभी बदलाव एक diffgrip सेशन में रखता है और आपको लिंक देता है।

> "diffgrip में मेरे कमेंट में कही गई बातों पर काम करो।"

एजेंट **diffgrip** में आपके कमेंट पढ़ता है और उनके अनुसार कोड बदलता है।

| MCP टूल             |                                                                                         |
|--------------------|-----------------------------------------------------------------------------------------|
| `list_sessions`    | सेशन और उनकी रिपॉज़िटरी की सूची, अनसुलझे कमेंट की संख्या के साथ।                                  |
| `create_session`   | एजेंट ने जिन रिपॉज़िटरी में बदलाव किए, उनके साथ सेशन जोड़ें और आपके लिए उसका लिंक पाएँ। नाम वैकल्पिक है। |
| `list_comments`    | किसी सेशन या उसकी किसी एक रिपॉज़िटरी के अनसुलझे कमेंट पढ़ें।                                      |
| `resolve_comments` | कमेंट को सुलझा हुआ चिह्नित करें। खुला हुआ पेज तुरंत अपडेट होता है।                                    |

एजेंट आपके कमेंट या सेशन को कभी संपादित या डिलीट नहीं करता।

## पुराने कमेंट साफ़ करें

```sh
diffgrip prune
```

पूरी हो चुकी ब्रांच और हटाए गए सेशन के कमेंट डिलीट करता है, अनसुलझे कमेंट भी।

----------

## diffgrip को बिल्ड करें

आपको Git, Go 1.27 या उससे नया, Node.js 22.12 या उससे नया, और Make चाहिए।

```sh
git clone https://github.com/bayashi/diffgrip.git
cd diffgrip
make build
```

| make कमांड |                                                                                                                            |
|-----------|----------------------------------------------------------------------------------------------------------------------------|
| `dev`     | ऐप को hot reload के साथ http://127.0.0.1:4999 पर शुरू करें। Go कोड बदलने पर सर्वर भी रीस्टार्ट होता है। API पोर्ट 9994 इस्तेमाल करता है। |
| `run`     | `make dev` जैसा ही, और पेज भी खोलता है।                                                                                       |
| `mock`    | सैंपल डेटा के साथ सिर्फ़ UI को http://127.0.0.1:5174 पर शुरू करें।                                                                   |
| `test`    | Go की जाँच और टेस्ट चलाएँ।                                                                                                     |
| `build`   | बाइनरी बिल्ड करें।                                                                                                            |

----------

## लाइसेंस

[The Artistic License 2.0](../../LICENSE)

## लेखक

Dai Okabayashi: https://github.com/bayashi
