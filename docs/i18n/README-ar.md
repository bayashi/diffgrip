<div dir="rtl">

<p align="center">
<a href="../../README.md">English</a> |
<a href="README-ja.md">日本語</a> |
<a href="README-zh.md">中文</a> |
<a href="README-hi.md">हिन्दी</a> |
العربية |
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

**diffgrip** عارض فروقات (diff) لعدة مستودعات، لك ولوكلاء الذكاء الاصطناعي لديك.

<p align="center">
<img src="../../screenshot/diffgrip-screenshot.png" alt="لقطة شاشة" />
</p>

* واجهة خفيفة ومحلية تعمل في المتصفح
* تبويب لكل مهمة، لتعمل على عدة مهام بالتوازي
* ينشئ وكلاء الذكاء الاصطناعي جلسة لكل مهمة عبر MCP

## التثبيت

نزّل الأرشيف وضع ملف **diffgrip** التنفيذي في أحد مجلدات <code dir="ltr">PATH</code> فحسب.

### Linux (x86-64)

</div>

```sh
mkdir -p ~/.local/bin
curl -fL https://github.com/bayashi/diffgrip/releases/latest/download/diffgrip-linux-amd64.tar.gz | tar -xzf - -C ~/.local/bin diffgrip
```

<div dir="rtl">

### macOS (Apple silicon)

</div>

```sh
sudo mkdir -p /usr/local/bin
curl -fL https://github.com/bayashi/diffgrip/releases/latest/download/diffgrip-macos-arm64.tar.gz | sudo tar -xzof - -C /usr/local/bin diffgrip
```

<div dir="rtl">

### Windows (PowerShell)

</div>

```powershell
curl.exe -fL -o "$env:TEMP\diffgrip.zip" https://github.com/bayashi/diffgrip/releases/latest/download/diffgrip-windows-amd64.zip
tar.exe -xf "$env:TEMP\diffgrip.zip" -C "$env:LOCALAPPDATA\Microsoft\WindowsApps" diffgrip.exe
```

<div dir="rtl">

## التشغيل

شغّل **diffgrip** وسيفتح في متصفحك.

</div>

```sh
diffgrip
```

<div dir="rtl">

أضف هناك أي مستودعات تريدها. اضغط <code dir="ltr">Ctrl+C</code> في الطرفية لإيقاف **diffgrip**.

| الخيار                              |                                                                     |
|-------------------------------------|---------------------------------------------------------------------|
| <code dir="ltr">--port N</code>     | استخدام منفذ آخر للصفحة. الافتراضي هو 4999 أو المنفذ المتاح التالي. |
| <code dir="ltr">--port-mcp N</code> | استخدام منفذ آخر لخادم MCP. الافتراضي هو 9949.                      |
| <code dir="ltr">--no-open</code>    | عدم فتح المتصفح.                                                    |
| <code dir="ltr">--version</code>    | عرض الإصدار.                                                        |

شغّل <code dir="ltr">diffgrip help</code> لعرض جميع الأوامر والخيارات.

## إنشاء جلسة من سطر الأوامر

</div>

```sh
# Add the current directory as a repository and start
diffgrip .

# Two repositories, with a name for the session
diffgrip --name "Login fix" ./api-repo ./web-repo
```

<div dir="rtl">

| الخيار                             |                                   |
|------------------------------------|-----------------------------------|
| <code dir="ltr">--name NAME</code> | اسم الجلسة. الافتراضي هو معرّفها.  |
| <code dir="ltr">--no-open</code>   | إضافة الجلسة فقط دون فتح المتصفح. |

## ربط وكيل ذكاء اصطناعي

خادم MCP: <code dir="ltr">http://127.0.0.1:9949/mcp</code>

مع Claude Code:

</div>

```sh
claude mcp add --transport http --scope user diffgrip http://127.0.0.1:9949/mcp
```

<div dir="rtl">

ثم اطلب من وكيلك:

> "اعرض كل تغييراتك في diffgrip."

يضع الوكيل كل تغييراته في جلسة diffgrip واحدة ويعطيك الرابط.

> "عالج تعليقاتي في diffgrip."

يقرأ الوكيل تعليقاتك في **diffgrip** ويعدّل الكود لمعالجتها.

| أداة MCP                                |                                                                                        |
|-----------------------------------------|----------------------------------------------------------------------------------------|
| <code dir="ltr">list_sessions</code>    | عرض الجلسات ومستودعاتها مع عدد التعليقات غير المحلولة.                                 |
| <code dir="ltr">create_session</code>   | إضافة جلسة بالمستودعات التي غيّرها الوكيل، والحصول على رابط لها من أجلك. الاسم اختياري. |
| <code dir="ltr">list_comments</code>    | قراءة التعليقات غير المحلولة في جلسة أو في أحد مستودعاتها.                             |
| <code dir="ltr">resolve_comments</code> | وضع علامة "محلول" على التعليقات. تتحدّث الصفحة المفتوحة فورًا.                           |

لا يعدّل الوكيل تعليقاتك أو جلساتك ولا يحذفها أبدًا.

## تنظيف التعليقات القديمة

</div>

```sh
diffgrip prune
```

<div dir="rtl">

يحذف تعليقات الفروع التي انتهى العمل عليها والجلسات المُزالة، حتى التعليقات غير المحلولة.

----------

## بناء diffgrip

تحتاج إلى Git وGo 1.27 أو أحدث وNode.js 22.12 أو أحدث وMake.

</div>

```sh
git clone https://github.com/bayashi/diffgrip.git
cd diffgrip
make build
```

<div dir="rtl">

| أمر make                     |                                                                                                                                     |
|------------------------------|-------------------------------------------------------------------------------------------------------------------------------------|
| <code dir="ltr">dev</code>   | تشغيل التطبيق على http://127.0.0.1:4999 مع إعادة التحميل التلقائي. يُعاد تشغيل الخادم أيضًا عند تغيير كود Go. تستخدم API المنفذ 9994. |
| <code dir="ltr">run</code>   | مثل <code dir="ltr">make dev</code> مع فتح الصفحة.                                                                                  |
| <code dir="ltr">mock</code>  | تشغيل الواجهة فقط ببيانات تجريبية على http://127.0.0.1:5174.                                                                        |
| <code dir="ltr">test</code>  | تشغيل فحوصات Go واختباراتها.                                                                                                        |
| <code dir="ltr">build</code> | بناء الملف التنفيذي.                                                                                                                |

----------

## الترخيص

[The Artistic License 2.0](../../LICENSE)

## المؤلف

Dai Okabayashi: https://github.com/bayashi

</div>
