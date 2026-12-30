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
<a href="README-id.md">Bahasa Indonesia</a> |
한국어
</p>

&nbsp;

<p align="center">
<img src="../../web/public/favicon.svg" width="64" height="64" alt="diffgrip">
</p>

<h1 align="center">diffgrip</h1>

**diffgrip**은 당신과 AI 에이전트를 위한 멀티 저장소 diff 뷰어입니다.

<p align="center">
<img src="../../screenshot/diffgrip-screenshot.png" alt="스크린샷" />
</p>

* 로컬 브라우저에서 가볍게 동작하는 UI
* 작업마다 탭을 나누어 여러 작업을 병렬로 진행
* AI 에이전트가 MCP를 통해 작업마다 세션을 생성

## 설치

압축 파일을 내려받아 **diffgrip** 바이너리를 `PATH`에 포함된 디렉터리에 두기만 하면 됩니다.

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

## 시작

**diffgrip**을 실행하면 브라우저에서 열립니다.

```sh
diffgrip
```

열린 화면에서 원하는 저장소를 추가하세요. **diffgrip**을 종료하려면 터미널에서 `Ctrl+C`를 누르세요.

| 옵션           |                                                                                        |
|----------------|----------------------------------------------------------------------------------------|
| `--port N`     | 페이지에 다른 포트를 사용합니다. 기본값은 4999이며, 사용 중이면 다음 빈 포트를 씁니다. |
| `--port-mcp N` | MCP 서버에 다른 포트를 사용합니다. 기본값은 9949입니다.                                |
| `--no-open`    | 브라우저를 열지 않습니다.                                                              |
| `--version`    | 버전을 표시합니다.                                                                     |

모든 명령과 옵션은 `diffgrip help`로 확인할 수 있습니다.

## 명령줄에서 세션 만들기

```sh
# 현재 디렉터리를 저장소로 추가하고 시작
diffgrip .

# 저장소 두 개로 이름 있는 세션 만들기
diffgrip --name "Login fix" ./api-repo ./web-repo
```

| 옵션          |                                           |
|---------------|-------------------------------------------|
| `--name NAME` | 세션 이름. 기본값은 세션 ID입니다.        |
| `--no-open`   | 세션만 추가하고 브라우저를 열지 않습니다. |

## AI 에이전트 연결

MCP 서버: `http://127.0.0.1:9949/mcp`

Claude Code의 경우:

```sh
claude mcp add --transport http --scope user diffgrip http://127.0.0.1:9949/mcp
```

그런 다음 에이전트에게 요청하세요.

> "변경 사항을 모두 diffgrip으로 보여 줘."

에이전트가 모든 변경 사항을 하나의 diffgrip 세션에 모으고 링크를 알려 줍니다.

> "diffgrip의 내 코멘트를 처리해 줘."

에이전트가 **diffgrip**의 코멘트를 읽고 그에 맞게 코드를 수정합니다.

| MCP 도구           |                                                                                                        |
|--------------------|--------------------------------------------------------------------------------------------------------|
| `list_sessions`    | 세션과 저장소 목록을 미해결 코멘트 수와 함께 보여 줍니다.                                              |
| `create_session`   | 에이전트가 변경한 저장소로 세션을 추가하고, 사용자에게 전달할 링크를 받습니다. 이름은 선택 사항입니다. |
| `list_comments`    | 세션 전체 또는 그 안의 한 저장소에 있는 미해결 코멘트를 읽습니다.                                      |
| `resolve_comments` | 코멘트를 해결됨으로 표시합니다. 열려 있는 페이지에 바로 반영됩니다.                                    |

에이전트는 코멘트나 세션을 수정하거나 삭제하지 않습니다.

## 오래된 코멘트 정리

```sh
diffgrip prune
```

작업이 끝난 브랜치와 제거한 세션의 코멘트를 삭제합니다. 미해결 코멘트도 포함됩니다.

----------

## diffgrip 빌드

Git, Go 1.27 이상, Node.js 22.12 이상, Make가 필요합니다.

```sh
git clone https://github.com/bayashi/diffgrip.git
cd diffgrip
make build
```

| make 명령 |                                                                                                                                     |
|-----------|-------------------------------------------------------------------------------------------------------------------------------------|
| `dev`     | 핫 리로드와 함께 http://127.0.0.1:4999 에서 앱을 시작합니다. Go 코드를 바꾸면 서버도 다시 시작합니다. API는 9994 포트를 사용합니다. |
| `run`     | `make dev`와 같고, 페이지도 엽니다.                                                                                                 |
| `mock`    | 샘플 데이터로 UI만 http://127.0.0.1:5174 에서 시작합니다.                                                                           |
| `test`    | Go 검사와 테스트를 실행합니다.                                                                                                      |
| `build`   | 바이너리를 빌드합니다.                                                                                                              |

----------

## 라이선스

[The Artistic License 2.0](../../LICENSE)

## 만든 사람

Dai Okabayashi: https://github.com/bayashi
