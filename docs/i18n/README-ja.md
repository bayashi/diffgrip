<p align="center">
<a href="../../README.md">English</a> |
日本語 |
<a href="README-zh.md">中文</a> |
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

**diffgrip** は、あなたと AI エージェントのための、複数リポジトリ対応の diff ビューアです。

<p align="center">
<img src="../../screenshot/diffgrip-screenshot.png" alt="スクリーンショット" />
</p>

* ローカルのブラウザで軽快に動く
* 作業ごとにタブを分けて、並行して進められる
* AI エージェントが、MCP 経由で作業ごとのセッションを作ってくれる

## インストール

アーカイブをダウンロードして、**diffgrip** のバイナリを `PATH` の通った場所に置くだけです。

### Linux (x86-64)

```sh
mkdir -p ~/.local/bin
curl -fL https://github.com/bayashi/diffgrip/releases/latest/download/diffgrip-linux-amd64.tar.gz | tar -xzf - -C ~/.local/bin diffgrip
```

### macOS (Apple シリコン)

```sh
sudo mkdir -p /usr/local/bin
curl -fL https://github.com/bayashi/diffgrip/releases/latest/download/diffgrip-macos-arm64.tar.gz | sudo tar -xzof - -C /usr/local/bin diffgrip
```

### Windows (PowerShell)

```powershell
curl.exe -fL -o "$env:TEMP\diffgrip.zip" https://github.com/bayashi/diffgrip/releases/latest/download/diffgrip-windows-amd64.zip
tar.exe -xf "$env:TEMP\diffgrip.zip" -C "$env:LOCALAPPDATA\Microsoft\WindowsApps" diffgrip.exe
```

## 起動

**diffgrip** を実行すると、ブラウザで開きます。

```sh
diffgrip
```

開いた画面で、好きなリポジトリを追加してください。止めるには、ターミナルで `Ctrl+C` を押します。

| オプション     |                                                                      |
|----------------|----------------------------------------------------------------------|
| `--port N`     | 画面のポートを変える。デフォルトは 4999 で、使用中なら次の空きポート |
| `--port-mcp N` | MCP サーバーのポートを変える。デフォルトは 9949                      |
| `--no-open`    | ブラウザを開かない                                                   |
| `--version`    | バージョンを表示する                                                 |

すべてのコマンドとオプションは `diffgrip help` で確認できます。

## コマンドラインからセッションを作る

```sh
# カレントディレクトリをリポジトリとして追加して起動
diffgrip .

# 2つのリポジトリで、名前付きのセッションを作る
diffgrip --name "Login fix" ./api-repo ./web-repo
```

| オプション    |                                                |
|---------------|------------------------------------------------|
| `--name NAME` | セッションの名前。デフォルトはセッションの ID  |
| `--no-open`   | セッションを追加するだけで、ブラウザを開かない |

## AI エージェントとつなぐ

MCP サーバー: `http://127.0.0.1:9949/mcp`

Claude Code の場合:

```sh
claude mcp add --transport http --scope user diffgrip http://127.0.0.1:9949/mcp
```

あとは、エージェントに頼むだけです。

> 「変更を全部 diffgrip で見せて」

エージェントが、すべての変更を1つの diffgrip セッションにまとめて、リンクを返します。

> 「diffgrip のコメントに対応して」

エージェントが **diffgrip** のコメントを読んで、コードを直します。

| MCP ツール         |                                                                                                |
|--------------------|------------------------------------------------------------------------------------------------|
| `list_sessions`    | セッションとそのリポジトリを、未解決のコメント数と一緒に一覧する                               |
| `create_session`   | エージェントが変更したリポジトリでセッションを作り、あなたに渡すリンクを返す。名前は省略できる |
| `list_comments`    | セッション全体か、その中の1つのリポジトリの、未解決のコメントを読む                            |
| `resolve_comments` | コメントを解決済みにする。開いている画面にもすぐ反映される                                     |

エージェントが、あなたのコメントやセッションを編集したり削除したりすることはありません。

## 古いコメントを片付ける

```sh
diffgrip prune
```

作業が終わったブランチと、削除したセッションのコメントを削除します。未解決のコメントも対象です。

----------

## diffgrip をビルドする

Git、Go 1.27 以降、Node.js 22.12 以降、Make が必要です。

```sh
git clone https://github.com/bayashi/diffgrip.git
cd diffgrip
make build
```

| make コマンド |                                                                                                                       |
|---------------|-----------------------------------------------------------------------------------------------------------------------|
| `dev`         | ホットリロード付きで http://127.0.0.1:4999 に起動する。Go のコードを変えるとサーバーも再起動する。API のポートは 9994 |
| `run`         | `make dev` と同じで、画面も開く                                                                                       |
| `mock`        | サンプルデータで、画面だけを http://127.0.0.1:5174 に起動する                                                         |
| `test`        | Go のチェックとテストを実行する                                                                                       |
| `build`       | バイナリをビルドする                                                                                                  |

----------

## ライセンス

[The Artistic License 2.0](../../LICENSE)

## 作者

Dai Okabayashi: https://github.com/bayashi
