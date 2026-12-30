<p align="center">
<a href="../../README.md">English</a> |
<a href="README-ja.md">日本語</a> |
中文 |
<a href="README-hi.md">हिन्दी</a> |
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

**diffgrip** 是为你和你的 AI 智能体打造的多仓库 diff 查看器。

<p align="center">
<img src="../../screenshot/diffgrip-screenshot.png" alt="截图" />
</p>

* 在本地浏览器中轻快运行
* 每个任务一个标签页，可以并行推进多项工作
* AI 智能体通过 MCP 为每个任务创建会话

## 安装

下载压缩包，把 **diffgrip** 可执行文件放到 `PATH` 中的目录即可。

### Linux (x86-64)

```sh
mkdir -p ~/.local/bin
curl -fL https://github.com/bayashi/diffgrip/releases/latest/download/diffgrip-linux-amd64.tar.gz | tar -xzf - -C ~/.local/bin diffgrip
```

### macOS (Apple 芯片)

```sh
sudo mkdir -p /usr/local/bin
curl -fL https://github.com/bayashi/diffgrip/releases/latest/download/diffgrip-macos-arm64.tar.gz | sudo tar -xzof - -C /usr/local/bin diffgrip
```

### Windows (PowerShell)

```powershell
curl.exe -fL -o "$env:TEMP\diffgrip.zip" https://github.com/bayashi/diffgrip/releases/latest/download/diffgrip-windows-amd64.zip
tar.exe -xf "$env:TEMP\diffgrip.zip" -C "$env:LOCALAPPDATA\Microsoft\WindowsApps" diffgrip.exe
```

## 启动

运行 **diffgrip**，它会在浏览器中打开。

```sh
diffgrip
```

在打开的页面中添加任意仓库。要停止 **diffgrip**，请在终端按 `Ctrl+C`。

| 选项           |                                                       |
|----------------|-------------------------------------------------------|
| `--port N`     | 更改页面端口。默认为 4999，被占用时使用下一个空闲端口 |
| `--port-mcp N` | 更改 MCP 服务器端口。默认为 9949                      |
| `--no-open`    | 不打开浏览器                                          |
| `--version`    | 显示版本                                              |

运行 `diffgrip help` 可查看所有命令和选项。

## 从命令行创建会话

```sh
# 将当前目录添加为仓库并启动
diffgrip .

# 用两个仓库创建一个命名会话
diffgrip --name "Login fix" ./api-repo ./web-repo
```

| 选项          |                          |
|---------------|--------------------------|
| `--name NAME` | 会话名称。默认为会话 ID  |
| `--no-open`   | 只添加会话，不打开浏览器 |

## 连接 AI 智能体

MCP 服务器：`http://127.0.0.1:9949/mcp`

以 Claude Code 为例：

```sh
claude mcp add --transport http --scope user diffgrip http://127.0.0.1:9949/mcp
```

然后直接告诉智能体：

> “在 diffgrip 中展示你的所有改动。”

智能体会把所有改动汇总到一个 diffgrip 会话中，并给你链接。

> “处理我在 diffgrip 中的评论。”

智能体会读取你在 **diffgrip** 中的评论，并相应地修改代码。

| MCP 工具           |                                                              |
|--------------------|--------------------------------------------------------------|
| `list_sessions`    | 列出会话及其仓库，以及未解决的评论数                         |
| `create_session`   | 用智能体改动过的仓库创建会话，并返回给你的链接。名称可以省略 |
| `list_comments`    | 读取整个会话或其中某个仓库的未解决评论                       |
| `resolve_comments` | 将评论标记为已解决。已打开的页面会立即更新                   |

智能体不会编辑或删除你的评论和会话。

## 清理旧评论

```sh
diffgrip prune
```

对于工作已完成的分支和已移除的会话，删除其中的评论。未解决的评论也包括在内。

----------

## 构建 diffgrip

需要 Git、Go 1.27 或更高版本、Node.js 22.12 或更高版本，以及 Make。

```sh
git clone https://github.com/bayashi/diffgrip.git
cd diffgrip
make build
```

| make 命令 |                                                                                                 |
|-----------|-------------------------------------------------------------------------------------------------|
| `dev`     | 在 http://127.0.0.1:4999 启动应用，支持热重载。修改 Go 代码后服务器也会重启。API 使用 9994 端口 |
| `run`     | 与 `make dev` 相同，并打开页面                                                                  |
| `mock`    | 使用示例数据，仅在 http://127.0.0.1:5174 启动界面                                               |
| `test`    | 运行 Go 检查和测试                                                                              |
| `build`   | 构建可执行文件                                                                                  |

----------

## 许可证

[The Artistic License 2.0](../../LICENSE)

## 作者

Dai Okabayashi: https://github.com/bayashi
