<p align="center">
<a href="../../README.md">English</a> |
<a href="README-ja.md">日本語</a> |
<a href="README-zh.md">中文</a> |
<a href="README-hi.md">हिन्दी</a> |
<a href="README-ar.md">العربية</a> |
<a href="README-es.md">Español</a> |
Français |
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

**diffgrip** est une visionneuse de diffs multi-dépôts pour vous et vos agents IA.

<p align="center">
<img src="../../screenshot/diffgrip-screenshot.png" alt="capture d'écran" />
</p>

* Interface légère et locale, dans le navigateur
* Un onglet par tâche, pour en mener plusieurs en parallèle
* Les agents IA créent une session pour chaque tâche via MCP

## Installer diffgrip

Téléchargez l'archive et placez simplement le binaire **diffgrip** dans votre `PATH`.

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

## Démarrer

Lancez **diffgrip** : il s'ouvre dans votre navigateur.

```sh
diffgrip
```

Ajoutez-y les dépôts de votre choix. Appuyez sur `Ctrl+C` dans le terminal pour arrêter **diffgrip**.

| Option         |                                                                                 |
|----------------|---------------------------------------------------------------------------------|
| `--port N`     | Utilise un autre port pour la page. Par défaut 4999, ou le prochain port libre. |
| `--port-mcp N` | Utilise un autre port pour le serveur MCP. Par défaut 9949.                     |
| `--no-open`    | N'ouvre pas le navigateur.                                                      |
| `--version`    | Affiche la version.                                                             |

Lancez `diffgrip help` pour voir toutes les commandes et options.

## Créer une session en ligne de commande

```sh
# Ajouter le répertoire courant comme dépôt et démarrer
diffgrip .

# Deux dépôts, avec un nom pour la session
diffgrip --name "Login fix" ./api-repo ./web-repo
```

| Option        |                                                         |
|---------------|---------------------------------------------------------|
| `--name NAME` | Nom de la session. Par défaut, son ID.                  |
| `--no-open`   | Ajoute seulement la session. N'ouvre pas le navigateur. |

## Connecter un agent IA

Serveur MCP : `http://127.0.0.1:9949/mcp`

Pour Claude Code :

```sh
claude mcp add --transport http --scope user diffgrip http://127.0.0.1:9949/mcp
```

Demandez ensuite à votre agent :

> « Montre toutes tes modifications dans diffgrip. »

L'agent regroupe toutes ses modifications dans une session diffgrip et vous donne le lien.

> « Traite mes commentaires dans diffgrip. »

L'agent lit vos commentaires dans **diffgrip** et met à jour le code pour en tenir compte.

| Outil MCP          |                                                                                                              |
|--------------------|--------------------------------------------------------------------------------------------------------------|
| `list_sessions`    | Liste les sessions et leurs dépôts, avec le nombre de commentaires non résolus.                              |
| `create_session`   | Ajoute une session avec les dépôts modifiés par l'agent et obtient un lien pour vous. Le nom est facultatif. |
| `list_comments`    | Lit les commentaires non résolus d'une session ou de l'un de ses dépôts.                                     |
| `resolve_comments` | Marque des commentaires comme résolus. La page ouverte se met à jour aussitôt.                               |

L'agent ne modifie et ne supprime jamais vos commentaires ni vos sessions.

## Nettoyer les anciens commentaires

```sh
diffgrip prune
```

Supprime les commentaires des branches terminées et des sessions retirées, même non résolus.

----------

## Compiler diffgrip

Il vous faut Git, Go 1.27 ou plus récent, Node.js 22.12 ou plus récent, et Make.

```sh
git clone https://github.com/bayashi/diffgrip.git
cd diffgrip
make build
```

| Commande make |                                                                                                                                                                   |
|---------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `dev`         | Démarre l'application sur http://127.0.0.1:4999 avec rechargement à chaud. Redémarre aussi le serveur quand vous modifiez du code Go. L'API utilise le port 9994. |
| `run`         | Comme `make dev`, et ouvre la page.                                                                                                                               |
| `mock`        | Démarre seulement l'interface avec des données d'exemple sur http://127.0.0.1:5174.                                                                               |
| `test`        | Lance les vérifications et les tests Go.                                                                                                                          |
| `build`       | Compile le binaire.                                                                                                                                               |

----------

## Licence

[The Artistic License 2.0](../../LICENSE)

## Auteur

Dai Okabayashi: https://github.com/bayashi
