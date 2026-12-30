<p align="center">
English |
<a href="docs/i18n/README-ja.md">日本語</a> |
<a href="docs/i18n/README-zh.md">中文</a> |
<a href="docs/i18n/README-hi.md">हिन्दी</a> |
<a href="docs/i18n/README-ar.md">العربية</a> |
<a href="docs/i18n/README-es.md">Español</a> |
<a href="docs/i18n/README-fr.md">Français</a> |
<a href="docs/i18n/README-pt.md">Português</a> |
<a href="docs/i18n/README-de.md">Deutsch</a> |
<a href="docs/i18n/README-tr.md">Türkçe</a> |
<a href="docs/i18n/README-id.md">Bahasa Indonesia</a> |
<a href="docs/i18n/README-ko.md">한국어</a>
</p>

<p align="center">
<img src="assets/diffgrip-ogp.png" alt="diffgrip" />
</p>

View diffs across multiple repositories in one place

## Features

* Lightweight, local, browser-based UI
* One tab per task, so you can work on several in parallel
* AI agents create a session for each task via MCP

## Install diffgrip

Download the archive and just put the **diffgrip** binary on your `PATH`.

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

## Start

Run **diffgrip**, and it opens in your browser.

```sh
diffgrip
```

Add any repositories there. Press `Ctrl+C` in the terminal to stop **diffgrip**.

| Option         |                                                                           |
|----------------|---------------------------------------------------------------------------|
| `--port N`     | Use another port for the page. The default is 4999, or the next free one. |
| `--port-mcp N` | Use another port for the MCP server. The default is 9949.                 |
| `--no-open`    | Do not open the browser.                                                  |
| `--version`    | Show the version.                                                         |

Run `diffgrip help` for all commands and options.

## Create a session from the command line

```sh
# Add the current directory as a repository and start
diffgrip .

# Two repositories, with a name for the session
diffgrip --name "Login fix" ./api-repo ./web-repo
```

| Option        |                                                |
|---------------|------------------------------------------------|
| `--name NAME` | Name of the session. The default is its ID.    |
| `--no-open`   | Only add the session. Do not open the browser. |

## Connect an AI agent

MCP server at `http://127.0.0.1:9949/mcp`

For Claude Code:

```sh
claude mcp add --transport http --scope user diffgrip http://127.0.0.1:9949/mcp
```

Then ask your agent,

> "Show all your changes in diffgrip."

The agent puts all its changes into one diffgrip session and gives you the link.

> "Address my comments in diffgrip."

The agent reads your comments in **diffgrip** and updates the code to address them.

| MCP Tool           |                                                                                                                 |
|--------------------|-----------------------------------------------------------------------------------------------------------------|
| `list_sessions`    | List the sessions and their repositories, with the number of open comments.                                     |
| `create_session`   | Add a session with the repositories that the agent changed, and get a link to it for you. The name is optional. |
| `list_comments`    | Read the open comments in one session, or in one of its repositories.                                           |
| `resolve_comments` | Mark comments as resolved. The open page updates right away.                                                    |

The agent never edits or deletes your comments or sessions.

## Clean up old comments

```sh
diffgrip prune
```

Deletes comments of finished branches and removed sessions, even unresolved ones.

----------

## Build diffgrip

You need Git, Go 1.27 or later, Node.js 22.12 or later, and Make.

```sh
git clone https://github.com/bayashi/diffgrip.git
cd diffgrip
make build
```

| make Command |                                                                                                                                 |
|---------|--------------------------------------------------------------------------------------------------------------------------------------|
| `dev`   | Start the app at http://127.0.0.1:4999 with hot reload. It also restarts the server when you change Go code. The API uses port 9994. |
| `run`   | Same as `make dev`, and open the page.                                                                                               |
| `mock`  | Start only the UI with sample data at http://127.0.0.1:5174.                                                                         |
| `test`  | Run the Go checks and tests.                                                                                                         |
| `build` | Build the binary.                                                                                                                    |

## Contributing

Bug reports and ideas are welcome in [Issues](https://github.com/bayashi/diffgrip/issues).

If your pull request changes how **diffgrip** behaves, please open an issue to discuss it first. For small fixes, feel free to send a pull request right away.

----------

## License

Copyright (c) 2027 Dai Okabayashi

[The Artistic License 2.0](LICENSE)

## Author

Dai Okabayashi: https://github.com/bayashi
