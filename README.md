<p align="center">
<img src="web/public/favicon.svg" width="64" height="64" alt="diffgrip">
</p>

Review diffs across multiple Git repositories in one place, and improve them in conversation with your AI agent.

<p align="center">
<img src="screenshot/diffgrip-screenshot.png" alt="screenshot" />
</p>

## Install diffgrip

`diffgrip` is a single binary. Download the archive and put the binary on your `PATH`.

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

### Build from source

You need Git, Go 1.27 or later, Node.js 22.12 or later, and Make.

```sh
git clone https://github.com/bayashi/diffgrip.git
cd diffgrip
make build
```

## Start

Run `diffgrip` to just start.

```sh
diffgrip
```

This opens the app in your browser, where you can add any repositories. Press Ctrl+C in the terminal to stop it.

| Option         |                                                                           |
|----------------|---------------------------------------------------------------------------|
| `--port N`     | Use another port for the page. The default is 4999, or the next free one. |
| `--port-mcp N` | Use another port for the MCP server. The default is 9949.                 |
| `--no-open`    | Do not open the browser.                                                  |
| `--version`    | Show the version.                                                         |

Run `diffgrip help` for all commands and options.

## Create a session from the command line

```sh
# The repository of the current folder
diffgrip .

# Two repositories, with a name for the session
diffgrip --name "Login fix" ./api-repo ./web-repo
```

This opens the session in your browser. When diffgrip is not running, it starts.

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

- "Show all your changes in diffgrip."  
  The agent creates a session with every repository it changed, and gives you a link to see all the diffs in one place.
- "Address my comments in diffgrip."  
  The agent reads the comments that you wrote on the diffs, and marks them as resolved when they are done.

It gets four tools:

| MCP Tool           |                                                                                                                 |
|--------------------|-----------------------------------------------------------------------------------------------------------------|
| `list_sessions`    | List the sessions and their repositories, with the number of open comments.                                     |
| `create_session`   | Add a session with the repositories that the agent changed, and get a link to it for you. The name is optional. |
| `list_comments`    | Read the open comments in one session, or in one of its repositories.                                           |
| `resolve_comments` | Mark comments as resolved. The open page updates right away.                                                    |

Through these tools, the agent cannot edit or delete your comments, or change the sessions that exist.

## Clean up old comments

```sh
diffgrip prune
```

This removes comments of finished branches and removed sessions, including open ones. It shows a list and asks first.

## Development

| Command      |                                                                                                                                      |
|--------------|--------------------------------------------------------------------------------------------------------------------------------------|
| `make dev`   | Start the app at http://127.0.0.1:4999 with hot reload. It also restarts the server when you change Go code. The API uses port 9994. |
| `make run`   | Same as `make dev`, and open the page.                                                                                               |
| `make mock`  | Start only the UI with sample data at http://127.0.0.1:5174.                                                                         |
| `make test`  | Run the Go checks and tests.                                                                                                         |
| `make build` | Build the binary.                                                                                                                    |

Stop `diffgrip` before you run `make dev` or `make run`, because they use the same ports.

----------

## License

[The Artistic License 2.0](LICENSE)

## Author

Dai Okabayashi: https://github.com/bayashi
