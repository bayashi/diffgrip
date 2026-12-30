<p align="center">
<a href="../../README.md">English</a> |
<a href="README-ja.md">日本語</a> |
<a href="README-zh.md">中文</a> |
<a href="README-hi.md">हिन्दी</a> |
<a href="README-ar.md">العربية</a> |
Español |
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

**diffgrip** es un visor de diffs multirrepositorio para ti y tus agentes de IA.

<p align="center">
<img src="../../screenshot/diffgrip-screenshot.png" alt="captura de pantalla" />
</p>

* Interfaz ligera y local en el navegador
* Una pestaña por tarea, para trabajar en varias en paralelo
* Los agentes de IA crean una sesión para cada tarea mediante MCP

## Instalar diffgrip

Descarga el archivo comprimido y simplemente coloca el binario de **diffgrip** en tu `PATH`.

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

Ejecuta **diffgrip** y se abrirá en tu navegador.

```sh
diffgrip
```

Añade allí los repositorios que quieras. Pulsa `Ctrl+C` en la terminal para detener **diffgrip**.

| Opción         |                                                                           |
|----------------|---------------------------------------------------------------------------|
| `--port N`     | Usa otro puerto para la página. Por defecto es 4999 o el siguiente libre. |
| `--port-mcp N` | Usa otro puerto para el servidor MCP. Por defecto es 9949.                |
| `--no-open`    | No abre el navegador.                                                     |
| `--version`    | Muestra la versión.                                                       |

Ejecuta `diffgrip help` para ver todos los comandos y opciones.

## Crear una sesión desde la línea de comandos

```sh
# Añade el directorio actual como repositorio e inicia
diffgrip .

# Dos repositorios, con un nombre para la sesión
diffgrip --name "Login fix" ./api-repo ./web-repo
```

| Opción        |                                             |
|---------------|---------------------------------------------|
| `--name NAME` | Nombre de la sesión. Por defecto es su ID.  |
| `--no-open`   | Solo añade la sesión. No abre el navegador. |

## Conectar un agente de IA

Servidor MCP en `http://127.0.0.1:9949/mcp`

Para Claude Code:

```sh
claude mcp add --transport http --scope user diffgrip http://127.0.0.1:9949/mcp
```

Después, pídele a tu agente:

> "Muestra todos tus cambios en diffgrip."

El agente reúne todos sus cambios en una sesión de diffgrip y te da el enlace.

> "Atiende mis comentarios en diffgrip."

El agente lee tus comentarios en **diffgrip** y actualiza el código para atenderlos.

| Herramienta MCP    |                                                                                                                |
|--------------------|----------------------------------------------------------------------------------------------------------------|
| `list_sessions`    | Lista las sesiones y sus repositorios, con el número de comentarios sin resolver.                              |
| `create_session`   | Añade una sesión con los repositorios que cambió el agente y obtiene un enlace para ti. El nombre es opcional. |
| `list_comments`    | Lee los comentarios sin resolver de una sesión o de uno de sus repositorios.                                   |
| `resolve_comments` | Marca comentarios como resueltos. La página abierta se actualiza al instante.                                  |

El agente nunca edita ni elimina tus comentarios ni tus sesiones.

## Limpiar comentarios antiguos

```sh
diffgrip prune
```

Elimina los comentarios de ramas terminadas y de sesiones quitadas, incluso los no resueltos.

----------

## Compilar diffgrip

Necesitas Git, Go 1.27 o posterior, Node.js 22.12 o posterior y Make.

```sh
git clone https://github.com/bayashi/diffgrip.git
cd diffgrip
make build
```

| Comando make |                                                                                                                                                          |
|--------------|----------------------------------------------------------------------------------------------------------------------------------------------------------|
| `dev`        | Inicia la aplicación en http://127.0.0.1:4999 con recarga en caliente. También reinicia el servidor cuando cambias código Go. La API usa el puerto 9994. |
| `run`        | Igual que `make dev`, y además abre la página.                                                                                                           |
| `mock`       | Inicia solo la interfaz con datos de ejemplo en http://127.0.0.1:5174.                                                                                   |
| `test`       | Ejecuta las comprobaciones y pruebas de Go.                                                                                                              |
| `build`      | Compila el binario.                                                                                                                                      |

----------

## Licencia

[The Artistic License 2.0](../../LICENSE)

## Autor

Dai Okabayashi: https://github.com/bayashi
