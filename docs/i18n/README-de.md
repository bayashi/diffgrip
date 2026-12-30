<p align="center">
<a href="../../README.md">English</a> |
<a href="README-ja.md">日本語</a> |
<a href="README-zh.md">中文</a> |
<a href="README-hi.md">हिन्दी</a> |
<a href="README-ar.md">العربية</a> |
<a href="README-es.md">Español</a> |
<a href="README-fr.md">Français</a> |
<a href="README-pt.md">Português</a> |
Deutsch |
<a href="README-tr.md">Türkçe</a> |
<a href="README-id.md">Bahasa Indonesia</a> |
<a href="README-ko.md">한국어</a>
</p>

<p align="center">
<img src="../../assets/diffgrip-ogp.png" alt="diffgrip" />
</p>

Diffs aus mehreren Repositories an einem Ort ansehen

## Funktionen

* Schlanke, lokale Oberfläche im Browser
* Ein Tab pro Aufgabe, damit du an mehreren parallel arbeiten kannst
* KI-Agenten erstellen über MCP eine Sitzung für jede Aufgabe

## diffgrip installieren

Lade das Archiv herunter und lege die **diffgrip**-Binärdatei einfach in ein Verzeichnis in deinem `PATH`.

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

## Starten

Starte **diffgrip**, und es öffnet sich in deinem Browser.

```sh
diffgrip
```

Füge dort beliebige Repositories hinzu. Drücke `Ctrl+C` im Terminal, um **diffgrip** zu beenden.

| Option         |                                                                                  |
|----------------|----------------------------------------------------------------------------------|
| `--port N`     | Anderen Port für die Seite verwenden. Standardmäßig 4999 oder der nächste freie. |
| `--port-mcp N` | Anderen Port für den MCP-Server verwenden. Standardmäßig 9949.                   |
| `--no-open`    | Den Browser nicht öffnen.                                                        |
| `--version`    | Die Version anzeigen.                                                            |

Mit `diffgrip help` siehst du alle Befehle und Optionen.

## Sitzung über die Kommandozeile erstellen

```sh
# Das aktuelle Verzeichnis als Repository hinzufügen und starten
diffgrip .

# Zwei Repositories, mit einem Namen für die Sitzung
diffgrip --name "Login fix" ./api-repo ./web-repo
```

| Option        |                                                       |
|---------------|-------------------------------------------------------|
| `--name NAME` | Name der Sitzung. Standardmäßig ihre ID.              |
| `--no-open`   | Die Sitzung nur hinzufügen. Den Browser nicht öffnen. |

## KI-Agenten anbinden

MCP-Server unter `http://127.0.0.1:9949/mcp`

Für Claude Code:

```sh
claude mcp add --transport http --scope user diffgrip http://127.0.0.1:9949/mcp
```

Dann sag deinem Agenten:

> „Zeig alle deine Änderungen in diffgrip.“

Der Agent fasst alle seine Änderungen in einer diffgrip-Sitzung zusammen und gibt dir den Link.

> „Arbeite meine Kommentare in diffgrip ab.“

Der Agent liest deine Kommentare in **diffgrip** und passt den Code entsprechend an.

| MCP-Tool           |                                                                                                                                   |
|--------------------|-----------------------------------------------------------------------------------------------------------------------------------|
| `list_sessions`    | Listet die Sitzungen und ihre Repositories mit der Anzahl offener Kommentare auf.                                                 |
| `create_session`   | Fügt eine Sitzung mit den Repositories hinzu, die der Agent geändert hat, und liefert einen Link für dich. Der Name ist optional. |
| `list_comments`    | Liest die offenen Kommentare einer Sitzung oder eines ihrer Repositories.                                                         |
| `resolve_comments` | Markiert Kommentare als erledigt. Die geöffnete Seite wird sofort aktualisiert.                                                   |

Der Agent bearbeitet oder löscht deine Kommentare und Sitzungen nie.

## Alte Kommentare aufräumen

```sh
diffgrip prune
```

Löscht Kommentare von abgeschlossenen Branches und entfernten Sitzungen, auch offene Kommentare.

----------

## diffgrip bauen

Du brauchst Git, Go 1.27 oder neuer, Node.js 22.12 oder neuer und Make.

```sh
git clone https://github.com/bayashi/diffgrip.git
cd diffgrip
make build
```

| make-Befehl |                                                                                                                                                 |
|-------------|-------------------------------------------------------------------------------------------------------------------------------------------------|
| `dev`       | Startet die App unter http://127.0.0.1:4999 mit Hot Reload. Bei Änderungen am Go-Code startet auch der Server neu. Die API verwendet Port 9994. |
| `run`       | Wie `make dev`, öffnet aber auch die Seite.                                                                                                     |
| `mock`      | Startet nur die Oberfläche mit Beispieldaten unter http://127.0.0.1:5174.                                                                       |
| `test`      | Führt die Go-Prüfungen und -Tests aus.                                                                                                          |
| `build`     | Baut die Binärdatei.                                                                                                                            |

----------

## Lizenz

[The Artistic License 2.0](../../LICENSE)

## Autor

Dai Okabayashi: https://github.com/bayashi
