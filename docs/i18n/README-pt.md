<p align="center">
<a href="../../README.md">English</a> |
<a href="README-ja.md">日本語</a> |
<a href="README-zh.md">中文</a> |
<a href="README-hi.md">हिन्दी</a> |
<a href="README-ar.md">العربية</a> |
<a href="README-es.md">Español</a> |
<a href="README-fr.md">Français</a> |
Português |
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

**diffgrip** é um visualizador de diffs multirrepositório para você e seus agentes de IA.

<p align="center">
<img src="../../screenshot/diffgrip-screenshot.png" alt="captura de tela" />
</p>

* Interface leve e local, no navegador
* Uma aba por tarefa, para trabalhar em várias em paralelo
* Agentes de IA criam uma sessão para cada tarefa via MCP

## Instalar o diffgrip

Baixe o arquivo compactado e basta colocar o binário do **diffgrip** no seu `PATH`.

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

## Iniciar

Execute **diffgrip** e ele abrirá no seu navegador.

```sh
diffgrip
```

Adicione ali os repositórios que quiser. Pressione `Ctrl+C` no terminal para parar o **diffgrip**.

| Opção          |                                                                    |
|----------------|--------------------------------------------------------------------|
| `--port N`     | Usa outra porta para a página. O padrão é 4999 ou a próxima livre. |
| `--port-mcp N` | Usa outra porta para o servidor MCP. O padrão é 9949.              |
| `--no-open`    | Não abre o navegador.                                              |
| `--version`    | Mostra a versão.                                                   |

Execute `diffgrip help` para ver todos os comandos e opções.

## Criar uma sessão pela linha de comando

```sh
# Adiciona o diretório atual como repositório e inicia
diffgrip .

# Dois repositórios, com um nome para a sessão
diffgrip --name "Login fix" ./api-repo ./web-repo
```

| Opção         |                                                 |
|---------------|-------------------------------------------------|
| `--name NAME` | Nome da sessão. O padrão é o ID dela.           |
| `--no-open`   | Apenas adiciona a sessão. Não abre o navegador. |

## Conectar um agente de IA

Servidor MCP em `http://127.0.0.1:9949/mcp`

Para o Claude Code:

```sh
claude mcp add --transport http --scope user diffgrip http://127.0.0.1:9949/mcp
```

Depois, peça ao seu agente:

> "Mostre todas as suas alterações no diffgrip."

O agente reúne todas as alterações em uma sessão do diffgrip e envia o link para você.

> "Atenda aos meus comentários no diffgrip."

O agente lê seus comentários no **diffgrip** e atualiza o código para atendê-los.

| Ferramenta MCP     |                                                                                                            |
|--------------------|------------------------------------------------------------------------------------------------------------|
| `list_sessions`    | Lista as sessões e seus repositórios, com o número de comentários não resolvidos.                          |
| `create_session`   | Adiciona uma sessão com os repositórios que o agente alterou e obtém um link para você. O nome é opcional. |
| `list_comments`    | Lê os comentários não resolvidos de uma sessão ou de um de seus repositórios.                              |
| `resolve_comments` | Marca comentários como resolvidos. A página aberta é atualizada na hora.                                   |

O agente nunca edita nem exclui seus comentários ou suas sessões.

## Limpar comentários antigos

```sh
diffgrip prune
```

Exclui os comentários de branches concluídos e de sessões removidas, mesmo os comentários não resolvidos.

----------

## Compilar o diffgrip

Você precisa de Git, Go 1.27 ou mais recente, Node.js 22.12 ou mais recente e Make.

```sh
git clone https://github.com/bayashi/diffgrip.git
cd diffgrip
make build
```

| Comando make |                                                                                                                                        |
|--------------|----------------------------------------------------------------------------------------------------------------------------------------|
| `dev`        | Inicia o app em http://127.0.0.1:4999 com hot reload. Também reinicia o servidor quando você altera código Go. A API usa a porta 9994. |
| `run`        | Igual a `make dev`, e também abre a página.                                                                                            |
| `mock`       | Inicia apenas a interface com dados de exemplo em http://127.0.0.1:5174.                                                               |
| `test`       | Executa as verificações e os testes de Go.                                                                                             |
| `build`      | Compila o binário.                                                                                                                     |

----------

## Licença

[The Artistic License 2.0](../../LICENSE)

## Autor

Dai Okabayashi: https://github.com/bayashi
