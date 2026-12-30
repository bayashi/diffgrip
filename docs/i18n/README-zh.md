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

<p align="center">
<img src="../../assets/diffgrip-ogp.png" alt="diffgrip" />
</p>

集中查看多个仓库的差异

## 特性

* 轻量的本地界面，在浏览器中即可使用
* 每个任务一个标签页，可并行处理多个任务
* AI Agent 通过 MCP 为每个任务创建会话

## 安装

下载压缩包，将 **diffgrip** 可执行文件放到 `PATH` 中的任意目录即可。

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

运行 **diffgrip** 后，会自动在浏览器中打开。

```sh
diffgrip
```

在打开的页面中添加任意仓库。在终端中按 `Ctrl+C` 可停止 **diffgrip**。

| 选项           |                                                       |
|----------------|-------------------------------------------------------|
| `--port N`     | 指定页面端口。默认为 4999，被占用时使用下一个空闲端口 |
| `--port-mcp N` | 指定 MCP 服务器端口。默认为 9949                      |
| `--no-open`    | 不打开浏览器                                          |
| `--version`    | 显示版本号                                            |

运行 `diffgrip help` 可查看所有命令和选项。

## 通过命令行创建会话

```sh
# 将当前目录添加为仓库并启动
diffgrip .

# 用两个仓库创建会话，并指定会话名称
diffgrip --name "Login fix" ./api-repo ./web-repo
```

| 选项          |                          |
|---------------|--------------------------|
| `--name NAME` | 会话名称。默认为会话 ID  |
| `--no-open`   | 仅添加会话，不打开浏览器 |

## 接入 AI Agent

MCP 服务器：`http://127.0.0.1:9949/mcp`

以 Claude Code 为例：

```sh
claude mcp add --transport http --scope user diffgrip http://127.0.0.1:9949/mcp
```

然后告诉 Agent：

> “在 diffgrip 中展示你的所有改动。”

Agent 会将所有改动汇总到一个 diffgrip 会话中，并把链接发给你。

> “处理我在 diffgrip 中的评论。”

Agent 会读取你在 **diffgrip** 中的评论，并据此修改代码。

| MCP 工具           |                                                                 |
|--------------------|-----------------------------------------------------------------|
| `list_sessions`    | 列出会话及其仓库，并显示未解决的评论数                          |
| `create_session`   | 用 Agent 改动过的仓库创建会话，并返回供你打开的链接。名称可省略 |
| `list_comments`    | 读取整个会话或其中某个仓库的未解决评论                          |
| `resolve_comments` | 将评论标记为已解决。已打开的页面会立即更新                      |

Agent 不会编辑或删除你的评论或会话。

## 清理旧评论

```sh
diffgrip prune
```

对于工作已完成的分支和已移除的会话，其中的评论会被删除，包括未解决的评论。

----------

## 从源码构建

需要 Git、Go 1.27 或更高版本、Node.js 22.12 或更高版本，以及 Make。

```sh
git clone https://github.com/bayashi/diffgrip.git
cd diffgrip
make build
```

| make 命令 |                                                                                                       |
|-----------|-------------------------------------------------------------------------------------------------------|
| `dev`     | 在 http://127.0.0.1:4999 启动应用，支持热重载。修改 Go 代码后，服务器也会自动重启。API 使用 9994 端口 |
| `run`     | 与 `make dev` 相同，并打开页面                                                                        |
| `mock`    | 使用示例数据，仅启动界面，地址为 http://127.0.0.1:5174                                                |
| `test`    | 运行 Go 代码检查和测试                                                                                |
| `build`   | 构建可执行文件                                                                                        |

----------

## 许可证

[The Artistic License 2.0](../../LICENSE)

## 作者

Dai Okabayashi: https://github.com/bayashi
