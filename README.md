# GlideFTP

![glide-ftp](./_images/glide-ftp.png)  

---

<table style="text-align:center;">  
  <tr>  
    <th colspan="3" style="text-align:center;">🇬🇧 Prerequisites / 🇫🇷 Prérequis</th>  
  </tr>  
  <tr>  
    <th style="text-align:center;">Ubuntu / Debian (22.04+)</th>  
    <th style="text-align:center;">Fedora</th>  
    <th style="text-align:center;">Arch Linux</th>  
  </tr>  
  <tr>  
    <td style="text-align:center;"><code>sudo apt install libwebkit2gtk-4.1-0</code></td>  
    <td style="text-align:center;"><code>sudo dnf install webkit2gtk4.1</code></td>  
    <td style="text-align:center;"><code>sudo pacman -S webkit2gtk-4.1</code></td>  
  </tr>  
</table>  

---

## 🇬🇧 English

**GlideFTP** is a free, open-source desktop FTP/SFTP client built with [Go](https://go.dev/) and [Wails v2](https://wails.io/), featuring a modern [Svelte](https://svelte.dev/) interface. It is designed to be fast, lightweight, and compatible with both **Windows** and **Linux**.  

### Features

- **FTP & SFTP support** - connect to any FTP or SFTP server
- **SSH key authentication** - supports OpenSSH key files, PuTTY `.ppk` format (v2/v3, RSA & Ed25519), interactive auth, and SSH agent
- **Dark & Light themes** - dark by default, switchable in settings
- **Custom accent color** - full RGB/HEX color picker to personalize the interface
- **English & French interface** - English by default, switchable in settings
- **Dual-panel file browser** - local files on the left, remote files on the right; toggle per panel between flat list view and hierarchical tree view (lazy-loaded, files visible with size indicator; double-click or arrow button to transfer)
- **Recursive folder transfers** - drag-and-drop or queue an entire folder for upload/download; the whole tree is walked and transferred file by file
- **Intra-panel copy/cut/paste** - Ctrl+C/X/V or right-click to copy, move, or duplicate files within the same panel (local-to-local or remote-to-remote)
- **Transfer queue** - with 3 tabs: pending, failed, and successful transfers; cancel in-progress transfers
- **Sound notifications** - optional sound alert (4 built-in tones, previewable) when a batch of transfers finishes; configurable in settings
- **Multi-file operations** - select multiple files with Ctrl+click, Shift+click, or rubber-band drag; transfer or delete the whole selection at once
- **Multi-connection tabs** - open several servers simultaneously; browser-style tabs appear between the toolbar and file panels; configurable limit (1-5) in settings
- **Quick connect** - reconnect or open an additional connection straight from the toolbar without going through the Site Manager
- **Site manager** - save, edit and quickly reconnect to your favorite servers; add notes to each site; reorder sites by drag-and-drop; duplicate a site in one click; selective export (choose which sites to include); export/import as JSON or encrypted `.gfe`
- **Native Linux packages** - available as `.deb` (Debian/Ubuntu), `.rpm` (Fedora/RHEL), and on the AUR (`glideftp-bin`) for Arch Linux; automatic releases via GitHub Actions on each version tag
- **Secure password storage** - passwords are stored encrypted in the OS keyring (gnome-keyring/kwallet on Linux, Windows Credential Manager on Windows), never in plain text, with an optional master password (see [Master password](#master-password))
- **Ask-password auth** - password is never saved; prompted at connect time
- **SFTP auto-coupling** - selecting SFTP automatically sets authentication to Interactive (or SSH Key) and vice versa
- **Path autocomplete** - dropdown suggestions while typing in the path bar
- **Smart local paths** - the local path bar expands `~`, `$VAR`/`${VAR}` (Linux) and `%VAR%` (Windows) environment variables
- **Full settings panel** - passive mode, timeout, concurrent transfers, speed limit, hidden files; export/import all settings as a JSON file to back up or transfer your configuration
- **Encryption support** - None, TLS (implicit), FTPES (explicit)
- **System trash on delete** - deleting a local file sends it to the OS trash (Linux: XDG Trash spec; Windows: Recycle Bin) rather than permanently deleting it
- **Connection keepalive** - a NOOP/ping is sent every 60 seconds to prevent the server from dropping idle connections; unexpected disconnects trigger a notification and automatic UI update
...  

### Logical Architecture Diagram

![](./_images/diagram.png)  

### Screenshots

|Main|Saved sites|
|----|-----|
| ![](./_images/main-en-d.png) | ![](./_images/saved-sites-en-d.png) |

|SFTP|Sites|
|----|-----------|
| ![](./_images/sftp-en-d.png) | ![](./_images/sites-fr-d.png) |

|Connected|Settings|
|---------|--------|
| ![](./_images/connected-fr-w.png) | ![](./_images/settings-en-d.png) |

### Download pre-built binaries

| File | Platform | Notes |
|---|---|---|
| `GlideFTP-Windows-vX.Y.Z.exe` | Windows | The executable itself, ready to run - requires WebView2 (built into Windows 10/11) |
| `GlideFTP-Windows-vX.Y.Z.7z` | Windows | Same executable in a 7z archive (`GlideFTP.exe`) |
| `GlideFTP-Linux-vX.Y.Z.tar.gz` / `.tar` | Linux binary | Requires `libwebkit2gtk-4.1` - see below |
| `GlideFTP-Linux-Debian-AppImage-vX.Y.Z.tar.gz` / `.tar` | Linux AppImage - **Debian/Ubuntu** | **Recommended** - self-contained, Ubuntu 22.04+ / Debian 12+ |
| `GlideFTP-Linux-Arch-AppImage-vX.Y.Z.tar.gz` / `.tar` | Linux AppImage - **Arch** | For Arch / modern Fedora |
| `GlideFTP-Linux-vX.Y.Z.deb` | Debian / Ubuntu | `sudo apt install ./GlideFTP-Linux-vX.Y.Z.deb` |
| `GlideFTP-Linux-vX.Y.Z.rpm` | Fedora / RHEL | `sudo dnf install GlideFTP-Linux-vX.Y.Z.rpm` |
| AUR: `glideftp-bin` | Arch Linux | `yay -S glideftp-bin` |

#### Linux - pre-built binary

The raw Linux binary dynamically links against `libwebkit2gtk-4.1`. If it is not installed on your system, the binary will refuse to start with a *"cannot open shared object file"* error. Install it first:

```bash
# Ubuntu / Debian (22.04+)
sudo apt install libwebkit2gtk-4.1-0

# Fedora
sudo dnf install webkit2gtk4.1

# Arch Linux
sudo pacman -S webkit2gtk-4.1
```

Then make it executable and run it:

```bash
chmod +x GlideFTP
./GlideFTP
```

#### Linux - password storage (keyring)

GlideFTP stores passwords in the **system keyring** (gnome-keyring or kwallet). These are usually pre-installed on major desktop environments. If the keyring daemon is not running, a warning banner appears in the Site Manager and passwords will not be saved (use "Ask password" auth instead).  

To check whether a keyring daemon is available:

```bash
pgrep -f gnome-keyring-daemon || pgrep -f kwalletd6 || echo "no keyring daemon found"
or
pacman -Qs gnome-keyring ; pacman -Qs kwallet
```

To install one if missing:

```bash
# Arch Linux - GNOME Keyring (recommended for non-KDE environments)
sudo pacman -S gnome-keyring

# Arch Linux - KWallet (for KDE/Plasma)
sudo pacman -S kwallet

# Ubuntu / Debian
sudo apt install gnome-keyring

# Fedora
sudo dnf install gnome-keyring
```

#### Linux - AppImage (recommended)

Two AppImage variants are provided - both are fully self-contained (no system library to install):

| Variant | File | Compatible with |
|---|---|---|
| **Debian/Ubuntu** ✓ recommended | `GlideFTP-Linux-Debian-AppImage-vX.Y.Z.*` | Ubuntu 22.04+, Debian 12+, Arch, and any distro with GLIBC 2.35+ |
| **Arch** | `GlideFTP-Linux-Arch-AppImage-vX.Y.Z.*` | Arch, modern Fedora (GLIBC 2.43+) |

If you are unsure which one to pick, use the **Debian/Ubuntu** variant - it runs on the widest range of distributions.  

> **Check your GLIBC version:** `ldd --version` (first line shows the version number)

```bash
# Debian/Ubuntu variant (recommended)
chmod +x GlideFTP-Debian-x86_64-v1.7.9.AppImage
./GlideFTP-Debian-x86_64-v1.7.9.AppImage

# Arch variant
chmod +x GlideFTP-Arch-x86_64-v1.7.9.AppImage
./GlideFTP-Arch-x86_64-v1.7.9.AppImage
```

## Master password

Since v1.8.1 the passwords of your sites are stored **encrypted** in the keyring, never in clear:

- **Without a master password** (default), they are encrypted with a key built into GlideFTP. Tools that dump every password stored on a computer only get unreadable text. This is scrambling, not real protection: someone studying GlideFTP itself could recover them.
- **With a master password** (Settings > Security), they are encrypted with a key that only this password opens (Argon2id + AES-256-GCM). GlideFTP starts locked and asks for it first, and it can lock itself after a chosen time of inactivity. Transfers keep running while it is locked.

There is **no way to recover a forgotten master password**. "Forgot your master password?" on the lock screen deletes the stored passwords (your sites are kept) so you are never locked out.

Not covered: malware running while GlideFTP is unlocked (keylogger, memory reading). Versions before 1.8.1 can't read the encrypted passwords: going back to one means typing them again.

## Uninstall completely

Removing the program leaves your settings, saved sites and passwords behind. To remove everything:

> **Tip:** delete your saved sites in GlideFTP (Manage sites) **before** uninstalling: this also removes their passwords from the system keyring.

### 1. Remove the program

| Installed with | Command / action |
|---|---|
| AUR | `sudo pacman -R glideftp-bin` |
| `.deb` | `sudo apt remove glideftp` |
| `.rpm` | `sudo dnf remove glideftp` |
| Linux binary / AppImage | delete the `GlideFTP` / `.AppImage` file |
| Windows | delete the `.exe` file |

### 2. Remove the data - Linux

| Path | Content |
|---|---|
| `~/.config/GlideFTP/` | settings, saved sites (without passwords), favourites, unfinished transfers, custom sound, master password key (`security.json`) |
| `~/.cache/GlideFTP/search-index/` | search index (if enabled) |
| `~/.local/share/<name>/` and `~/.cache/<name>/` | interface data (column widths, recent colours...). `<name>` is the name of the executable: `glideftp` (AUR, .deb, .rpm), `GlideFTP` (Linux binary), `GlideFTP-Debian-x86_64-vX.Y.Z.AppImage` / `GlideFTP-Arch-x86_64-vX.Y.Z.AppImage` (one folder per AppImage version) |
| `/tmp/GlideFTP/` | temporary files (emptied automatically at each start and exit) |
| System keyring | site passwords, service `GlideFTP` |

`~/.config`, `~/.cache` and `~/.local/share` are the default values of `$XDG_CONFIG_HOME`, `$XDG_CACHE_HOME` and `$XDG_DATA_HOME`.  

```bash
rm -rf ~/.config/GlideFTP ~/.cache/GlideFTP* ~/.cache/glideftp \
       ~/.local/share/GlideFTP* ~/.local/share/glideftp /tmp/GlideFTP
# Passwords (package libsecret-tools / libsecret), or delete the "GlideFTP" entries in Seahorse / KWallet
secret-tool clear service GlideFTP
```

### 3. Remove the data - Windows

| Path | Content |
|---|---|
| `%APPDATA%\GlideFTP\` | settings, saved sites (without passwords), favourites, unfinished transfers, custom sound, master password key (`security.json`) |
| `%LOCALAPPDATA%\GlideFTP\search-index\` | search index (if enabled) |
| `%APPDATA%\<name>.exe\` | interface data (WebView2). `<name>.exe` is the name of the executable, e.g. `GlideFTP-Windows-v1.8.0.exe` or `GlideFTP.exe` (one folder per executable name) |
| `%TEMP%\GlideFTP\` | temporary files (emptied automatically at each start and exit) |
| Credential Manager > Windows Credentials | site passwords, entries `GlideFTP:...` |

In PowerShell:

```powershell
Remove-Item -Recurse -Force "$env:APPDATA\GlideFTP", "$env:APPDATA\GlideFTP*.exe", "$env:LOCALAPPDATA\GlideFTP", "$env:TEMP\GlideFTP" -ErrorAction SilentlyContinue
cmdkey /list | Select-String -AllMatches 'GlideFTP:\S+' | ForEach-Object { $_.Matches.Value } | ForEach-Object { cmdkey /delete:$_ }
```

# Build from source

### Prerequisites

- [Go](https://go.dev/dl/) 1.21+
- [Node.js](https://nodejs.org/) 18+
- [Wails v2](https://wails.io/docs/gettingstarted/installation)

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```

On **Linux**, the WebKit2GTK **development** package is required to compile:

```bash
# Arch Linux
sudo pacman -S webkit2gtk-4.1

# Ubuntu / Debian (22.04+)
sudo apt install libwebkit2gtk-4.1-dev

# Fedora
sudo dnf install webkit2gtk4.1-devel
```

### Build

```bash
git clone https://github.com/Quirky1869/GlideFTP.git
cd GlideFTP
```

**Using the build script (recommended):**  

```bash
./make.sh all 1.7.9                 # all: Linux binary + Windows exe + AppImages + .deb + .rpm
./make.sh linux 1.7.9               # Linux binary only      → build/bin/linux/GlideFTP-v1.7.9
./make.sh windows 1.7.9             # Windows exe only       → build/bin/windows/GlideFTP-v1.7.9.exe
./make.sh appimage 1.7.9            # Arch + Debian AppImages (both lines below)
./make.sh appimage-arch 1.7.9       # Arch AppImage          → build/bin/linux/GlideFTP-Arch-x86_64-v1.7.9.AppImage
./make.sh appimage-debian 1.7.9     # Debian/Ubuntu AppImage → build/bin/linux/GlideFTP-Debian-x86_64-v1.7.9.AppImage
./make.sh deb 1.7.9                 # .deb package           → build/bin/linux/GlideFTP-Linux-v1.7.9.deb
./make.sh rpm 1.7.9                 # .rpm package           → build/bin/linux/GlideFTP-Linux-v1.7.9.rpm
./make.sh packages 1.7.9            # .deb + .rpm
echo '1.7.9' > VERSION && ./make.sh # VERSION file: no version argument needed (no target = all)
./make.sh -h                        # show all targets and options
```

> The version is required for every target (it is part of every output file name), unless a `VERSION` file exists.  
> `appimage` / `appimage-arch` require `curl`/`wget` (downloads `linuxdeploy` on first run, cached in `tools/`) and `imagemagick`.  
> `appimage-debian`, `deb`, and `rpm` require **Docker** or **Podman**.

**Manual commands:**  

```bash
# Linux (requires webkit2gtk-4.1)
wails build -tags webkit2_41

# Windows cross-compile from Linux (requires mingw-w64-gcc)
# Install on Arch : sudo pacman -S mingw-w64-gcc
CC=x86_64-w64-mingw32-gcc CGO_ENABLED=1 GOOS=windows wails build -platform windows/amd64
```

> **Note:** Windows uses WebView2 (built into Windows 10/11), so the `-tags webkit2_41` flag is not needed for Windows builds.

### Run

```bash
# Linux binary
./build/bin/linux/GlideFTP-v1.7.9

# Linux AppImage - Debian/Ubuntu variant (recommended)
./build/bin/linux/GlideFTP-Debian-x86_64-v1.7.9.AppImage

# Linux AppImage - Arch variant
./build/bin/linux/GlideFTP-Arch-x86_64-v1.7.9.AppImage

# Windows
build\bin\windows\GlideFTP-v1.7.9.exe
```

### Releases

Releases are available [here](https://github.com/Quirky1869/GlideFTP/releases)  

### Tech Stack

| Layer | Technology |
|---|---|
| Backend | Go - FTP (`jlaffaye/ftp`), SFTP (`pkg/sftp`, `x/crypto/ssh`) |
| UI Framework | Wails v2 |
| Frontend | Svelte + Vite |
| Config storage | JSON files in OS user config directory |

---

## 🇫🇷 Français

**GlideFTP** est un client FTP/SFTP de bureau gratuit et open-source, développé avec [Go](https://go.dev/) et [Wails v2](https://wails.io/), doté d'une interface moderne en [Svelte](https://svelte.dev/). Il est conçu pour être rapide, léger, et compatible avec **Windows** et **Linux**.  

### Fonctionnalités

- **Support FTP & SFTP** - connexion à n'importe quel serveur FTP ou SFTP
- **Authentification par clé SSH** - fichiers OpenSSH, format PuTTY `.ppk` (v2/v3, RSA & Ed25519), auth interactive, et SSH agent
- **Thèmes sombre & clair** - sombre par défaut, modifiable dans les paramètres
- **Couleur d'accentuation personnalisable** - sélecteur de couleur RGB/HEX pour personnaliser l'interface
- **Interface en anglais & français** - anglais par défaut, modifiable dans les paramètres
- **Explorateur double panneau** - fichiers locaux à gauche, fichiers distants à droite ; basculez par panneau entre la vue liste et une vue arborescente hiérarchique (chargement paresseux, fichiers visibles avec indicateur de taille ; double-clic ou bouton flèche pour transférer)
- **Transferts de dossiers récursifs** - glissez-déposez ou mettez en file un dossier entier pour l'upload/download ; toute l'arborescence est parcourue et transférée fichier par fichier
- **Copier/couper/coller intra-panneau** - Ctrl+C/X/V ou clic droit pour copier, déplacer ou dupliquer des fichiers au sein d'un même panneau (local vers local ou distant vers distant)
- **File de transfert** - avec 3 onglets : en attente, échoués et réussis ; annulation des transferts en cours
- **Notifications sonores** - alerte sonore optionnelle (4 sons intégrés, avec écoute préalable) une fois qu'un lot de transferts est terminé ; configurable dans les paramètres
- **Opérations multi-fichiers** - sélection multiple avec Ctrl+clic, Shift+clic ou sélection à la souris ; transfert ou suppression de toute la sélection en une fois
- **Onglets multi-connexion** - ouvrez plusieurs serveurs simultanément ; des onglets style navigateur apparaissent entre la barre d'outils et les panneaux de fichiers ; limite configurable (1 à 5) dans les paramètres
- **Connexion rapide** - reconnectez-vous ou ouvrez une connexion supplémentaire directement depuis la barre d'outils, sans passer par le Gestionnaire de sites
- **Gestionnaire de sites** - enregistrez, modifiez et reconnectez-vous rapidement à vos serveurs favoris ; ajoutez des notes à chaque site ; réorganisez les sites par glisser-déposer ; dupliquez un site en un clic ; export sélectif (choisissez quels sites inclure) ; exportez/importez en JSON ou en `.gfe` chiffré
- **Paquets Linux natifs** - disponible en `.deb` (Debian/Ubuntu), `.rpm` (Fedora/RHEL), et sur l'AUR (`glideftp-bin`) pour Arch Linux ; releases automatisées via GitHub Actions à chaque tag de version
- **Stockage sécurisé des mots de passe** - les mots de passe sont stockés chiffrés dans le keyring système (gnome-keyring/kwallet sur Linux, Gestionnaire de mots de passe Windows), jamais en clair, avec un mot de passe maître en option (voir [Mot de passe maître](#mot-de-passe-maître))
- **Auth demande de mot de passe** - le mot de passe n'est jamais enregistré ; saisi au moment de la connexion
- **Couplage automatique SFTP** - sélectionner SFTP active automatiquement l'authentification Interactive (ou Clé SSH) et inversement
- **Autocomplétion de chemin** - suggestions dans la barre de chemin lors de la saisie
- **Chemins locaux intelligents** - la barre de chemin local développe `~`, `$VAR`/`${VAR}` (Linux) et `%VAR%` (Windows)
- **Panneau de paramètres complet** - mode passif, délai de connexion, transferts simultanés, limite de vitesse, fichiers cachés ; export/import de tous les paramètres en fichier JSON pour sauvegarder ou transférer votre configuration
- **Support du chiffrement** - Aucun, TLS (implicite), FTPES (explicite)
- **Corbeille système à la suppression** - la suppression d'un fichier local l'envoie dans la corbeille de l'OS (Linux : spec XDG Trash ; Windows : Corbeille) plutôt que de le supprimer définitivement
- **Keepalive de connexion** - un NOOP/ping est envoyé toutes les 60 secondes pour éviter qu'un serveur coupe une connexion inactive ; une déconnexion inattendue affiche une notification et met à jour l'interface automatiquement
...

### Schéma logique de l'architecture

![](./_images/diagram.png)

### Screenshots

|Main|Sites Sauvegardés|
|:----:|:-----:|
| ![](./_images/main-en-d.png) | ![](./_images/saved-sites-en-d.png) |

|SFTP|Sites|
|:----:|:-----------:|
| ![](./_images/sftp-fr-w.png) | ![](./_images/sites-fr-d.png) |

|Connecté|Paramètres|
|:---------:|:--------:|
| ![](./_images/connected-fr-w.png) | ![](./_images/parametres-fr-d.png) |

### Télécharger les binaires pré-compilés

| Fichier | Plateforme | Notes |
|---|---|---|
| `GlideFTP-Windows-vX.Y.Z.exe` | Windows | L'exécutable directement, prêt à lancer - nécessite WebView2 (intégré à Windows 10/11) |
| `GlideFTP-Windows-vX.Y.Z.7z` | Windows | Le même exécutable dans une archive 7z (`GlideFTP.exe`) |
| `GlideFTP-Linux-vX.Y.Z.tar.gz` / `.tar` | Binaire Linux | Nécessite `libwebkit2gtk-4.1` - voir ci-dessous |
| `GlideFTP-Linux-Debian-AppImage-vX.Y.Z.tar.gz` / `.tar` | AppImage Linux - **Debian/Ubuntu** | **Recommandé** - autonome, Ubuntu 22.04+ / Debian 12+ |
| `GlideFTP-Linux-Arch-AppImage-vX.Y.Z.tar.gz` / `.tar` | AppImage Linux - **Arch** | Pour Arch / Fedora récente |
| `GlideFTP-Linux-vX.Y.Z.deb` | Debian / Ubuntu | `sudo apt install ./GlideFTP-Linux-vX.Y.Z.deb` |
| `GlideFTP-Linux-vX.Y.Z.rpm` | Fedora / RHEL | `sudo dnf install GlideFTP-Linux-vX.Y.Z.rpm` |
| AUR : `glideftp-bin` | Arch Linux | `yay -S glideftp-bin` |

#### Linux - binaire pré-compilé

Le binaire Linux est lié dynamiquement à `libwebkit2gtk-4.1`. Si cette bibliothèque n'est pas installée sur votre système, le binaire refusera de démarrer avec une erreur *"cannot open shared object file"*. Installez-la d'abord :

```bash
# Ubuntu / Debian (22.04+)
sudo apt install libwebkit2gtk-4.1-0

# Fedora
sudo dnf install webkit2gtk4.1

# Arch Linux
sudo pacman -S webkit2gtk-4.1
```

Rendez ensuite le binaire exécutable et lancez-le :

```bash
chmod +x GlideFTP
./GlideFTP
```

#### Linux - stockage des mots de passe (keyring)

GlideFTP stocke les mots de passe dans le **keyring système** (gnome-keyring ou kwallet). Ces démons sont généralement pré-installés sur les environnements de bureau courants. Si aucun démon keyring n'est actif, une bannière d'avertissement s'affiche dans le Gestionnaire de sites et les mots de passe ne seront pas enregistrés (utilisez l'auth "Demander le mot de passe" à la place).  

Pour vérifier si un démon keyring est disponible :

```bash
pgrep -f gnome-keyring-daemon || pgrep -f kwalletd6 || echo "aucun démon keyring trouvé"
ou
pacman -Qs gnome-keyring ; pacman -Qs kwallet
```

Pour en installer un si nécessaire :

```bash
# Arch Linux - GNOME Keyring (recommandé hors KDE)
sudo pacman -S gnome-keyring

# Arch Linux - KWallet (pour KDE/Plasma)
sudo pacman -S kwallet

# Ubuntu / Debian
sudo apt install gnome-keyring

# Fedora
sudo dnf install gnome-keyring
```

#### Linux - AppImage (recommandé)

Deux variantes d'AppImage sont disponibles - toutes deux sont entièrement autonomes (aucune bibliothèque système à installer) :

| Variante | Fichier | Compatible avec |
|---|---|---|
| **Debian/Ubuntu** ✓ recommandée | `GlideFTP-Linux-Debian-AppImage-vX.Y.Z.*` | Ubuntu 22.04+, Debian 12+, Arch, et toute distro avec GLIBC 2.35+ |
| **Arch** | `GlideFTP-Linux-Arch-AppImage-vX.Y.Z.*` | Arch, Fedora récente (GLIBC 2.43+) |

En cas de doute, choisissez la variante **Debian/Ubuntu** - elle est compatible avec le plus grand nombre de distributions.  

> **Vérifier votre version de GLIBC :** `ldd --version` (la première ligne indique le numéro de version)

```bash
# Variante Debian/Ubuntu (recommandée)
chmod +x GlideFTP-Debian-x86_64-v1.7.9.AppImage
./GlideFTP-Debian-x86_64-v1.7.9.AppImage

# Variante Arch
chmod +x GlideFTP-Arch-x86_64-v1.7.9.AppImage
./GlideFTP-Arch-x86_64-v1.7.9.AppImage
```

## Mot de passe maître

Depuis la v1.8.1, les mots de passe de vos sites sont stockés **chiffrés** dans le trousseau, jamais en clair :

- **Sans mot de passe maître** (par défaut), ils sont chiffrés avec une clé intégrée à GlideFTP. Les outils qui récupèrent tous les mots de passe d'un ordinateur n'obtiennent qu'un texte illisible. C'est un brouillage, pas une vraie protection : quelqu'un qui étudie GlideFTP lui-même pourrait les retrouver.
- **Avec un mot de passe maître** (Paramètres > Sécurité), ils sont chiffrés avec une clé que seul ce mot de passe ouvre (Argon2id + AES-256-GCM). GlideFTP démarre verrouillé et le demande d'abord, et peut se verrouiller seul après un temps d'inactivité choisi. Les transferts continuent pendant le verrouillage.

Il n'existe **aucun moyen de récupérer un mot de passe maître oublié**. « Mot de passe maître oublié ? » sur l'écran de verrouillage supprime les mots de passe enregistrés (vos sites restent) : vous n'êtes donc jamais bloqué.

Non couvert : un programme malveillant qui tourne pendant que GlideFTP est déverrouillé (enregistreur de frappe, lecture de la mémoire). Les versions antérieures à la 1.8.1 ne savent pas lire les mots de passe chiffrés : revenir à l'une d'elles oblige à les retaper.

## Désinstallation complète

Supprimer le programme laisse vos paramètres, sites enregistrés et mots de passe. Pour tout supprimer :

> **Astuce :** supprimez vos sites enregistrés dans GlideFTP (Gérer les sites) **avant** de désinstaller : leurs mots de passe sont alors aussi retirés du trousseau système.

### 1. Supprimer le programme

| Installé avec | Commande / action |
|---|---|
| AUR | `sudo pacman -R glideftp-bin` |
| `.deb` | `sudo apt remove glideftp` |
| `.rpm` | `sudo dnf remove glideftp` |
| Binaire Linux / AppImage | supprimer le fichier `GlideFTP` / `.AppImage` |
| Windows | supprimer le fichier `.exe` |

### 2. Supprimer les données - Linux

| Chemin | Contenu |
|---|---|
| `~/.config/GlideFTP/` | paramètres, sites enregistrés (sans mots de passe), favoris, transferts non terminés, son personnalisé, clé du mot de passe maître (`security.json`) |
| `~/.cache/GlideFTP/search-index/` | index de recherche (s'il est activé) |
| `~/.local/share/<nom>/` et `~/.cache/<nom>/` | données de l'interface (largeur des colonnes, couleurs récentes...). `<nom>` est le nom de l'exécutable : `glideftp` (AUR, .deb, .rpm), `GlideFTP` (binaire Linux), `GlideFTP-Debian-x86_64-vX.Y.Z.AppImage` / `GlideFTP-Arch-x86_64-vX.Y.Z.AppImage` (un dossier par version d'AppImage) |
| `/tmp/GlideFTP/` | fichiers temporaires (vidé automatiquement à chaque démarrage et fermeture) |
| Trousseau système | mots de passe des sites, service `GlideFTP` |

`~/.config`, `~/.cache` et `~/.local/share` sont les valeurs par défaut de `$XDG_CONFIG_HOME`, `$XDG_CACHE_HOME` et `$XDG_DATA_HOME`.

```bash
rm -rf ~/.config/GlideFTP ~/.cache/GlideFTP* ~/.cache/glideftp \
       ~/.local/share/GlideFTP* ~/.local/share/glideftp /tmp/GlideFTP
# Mots de passe (paquet libsecret-tools / libsecret), ou supprimer les entrées "GlideFTP" dans Seahorse / KWallet
secret-tool clear service GlideFTP
```

### 3. Supprimer les données - Windows

| Chemin | Contenu |
|---|---|
| `%APPDATA%\GlideFTP\` | paramètres, sites enregistrés (sans mots de passe), favoris, transferts non terminés, son personnalisé, clé du mot de passe maître (`security.json`) |
| `%LOCALAPPDATA%\GlideFTP\search-index\` | index de recherche (s'il est activé) |
| `%APPDATA%\<nom>.exe\` | données de l'interface (WebView2). `<nom>.exe` est le nom de l'exécutable, par ex. `GlideFTP-Windows-v1.8.0.exe` ou `GlideFTP.exe` (un dossier par nom d'exécutable) |
| `%TEMP%\GlideFTP\` | fichiers temporaires (vidé automatiquement à chaque démarrage et fermeture) |
| Gestionnaire d'identification > Informations d'identification Windows | mots de passe des sites, entrées `GlideFTP:...` |

Dans PowerShell :

```powershell
Remove-Item -Recurse -Force "$env:APPDATA\GlideFTP", "$env:APPDATA\GlideFTP*.exe", "$env:LOCALAPPDATA\GlideFTP", "$env:TEMP\GlideFTP" -ErrorAction SilentlyContinue
cmdkey /list | Select-String -AllMatches 'GlideFTP:\S+' | ForEach-Object { $_.Matches.Value } | ForEach-Object { cmdkey /delete:$_ }
```

# Compiler depuis les sources

### Prérequis

- [Go](https://go.dev/dl/) 1.21+
- [Node.js](https://nodejs.org/) 18+
- [Wails v2](https://wails.io/docs/gettingstarted/installation)

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```

Sur **Linux**, le paquet de **développement** WebKit2GTK est nécessaire pour compiler :

```bash
# Arch Linux
sudo pacman -S webkit2gtk-4.1

# Ubuntu / Debian (22.04+)
sudo apt install libwebkit2gtk-4.1-dev

# Fedora
sudo dnf install webkit2gtk4.1-devel
```

### Compiler

```bash
git clone https://github.com/Quirky1869/GlideFTP.git
cd GlideFTP
```

**Via le script de build (recommandé) :**  

```bash
./make.sh all 1.7.9                 # tout : binaire Linux + exe Windows + AppImages + .deb + .rpm
./make.sh linux 1.7.9               # Linux seulement        → build/bin/linux/GlideFTP-v1.7.9
./make.sh windows 1.7.9             # Windows seulement      → build/bin/windows/GlideFTP-v1.7.9.exe
./make.sh appimage 1.7.9            # AppImages Arch + Debian (les deux lignes suivantes)
./make.sh appimage-arch 1.7.9       # AppImage Arch          → build/bin/linux/GlideFTP-Arch-x86_64-v1.7.9.AppImage
./make.sh appimage-debian 1.7.9     # AppImage Debian/Ubuntu → build/bin/linux/GlideFTP-Debian-x86_64-v1.7.9.AppImage
./make.sh deb 1.7.9                 # paquet .deb            → build/bin/linux/GlideFTP-Linux-v1.7.9.deb
./make.sh rpm 1.7.9                 # paquet .rpm            → build/bin/linux/GlideFTP-Linux-v1.7.9.rpm
./make.sh packages 1.7.9            # .deb + .rpm
echo '1.7.9' > VERSION && ./make.sh # fichier VERSION : plus besoin de passer la version (sans cible = tout)
./make.sh -h                        # afficher toutes les cibles et options
```

> La version est obligatoire pour toutes les cibles (elle fait partie de chaque nom de fichier produit), sauf si un fichier `VERSION` existe.  
> `appimage` / `appimage-arch` nécessitent `curl`/`wget` (télécharge `linuxdeploy` au premier run, mis en cache dans `tools/`) et `imagemagick`.  
> `appimage-debian`, `deb` et `rpm` nécessitent **Docker** ou **Podman**.

**Commandes manuelles :**  

```bash
# Linux (nécessite webkit2gtk-4.1)
wails build -tags webkit2_41

# Cross-compilation Windows depuis Linux (nécessite mingw-w64-gcc)
# Installation sur Arch : sudo pacman -S mingw-w64-gcc
CC=x86_64-w64-mingw32-gcc CGO_ENABLED=1 GOOS=windows wails build -platform windows/amd64
```

> **Note :** Windows utilise WebView2 (intégré à Windows 10/11), le flag `-tags webkit2_41` n'est donc pas nécessaire pour les builds Windows.

### Lancer

```bash
# Binaire Linux
./build/bin/linux/GlideFTP-v1.7.9

# AppImage Linux - variante Debian/Ubuntu (recommandée)
./build/bin/linux/GlideFTP-Debian-x86_64-v1.7.9.AppImage

# AppImage Linux - variante Arch
./build/bin/linux/GlideFTP-Arch-x86_64-v1.7.9.AppImage

# Windows
build\bin\windows\GlideFTP-v1.7.9.exe
```

### Releases

Les [releases](https://github.com/Quirky1869/GlideFTP/releases) sont disponibles [ici](https://github.com/Quirky1869/GlideFTP/releases)  

### Stack technique

| Couche | Technologie |
|---|---|
| Backend | Go - FTP (`jlaffaye/ftp`), SFTP (`pkg/sftp`, `x/crypto/ssh`) |
| Framework UI | Wails v2 |
| Frontend | Svelte + Vite |
| Stockage config | Fichiers JSON dans le répertoire de config utilisateur |

---

Project developed by [Quirky](https://github.com/Quirky1869)  

<a href="https://github.com/Quirky1869" target="_blank">  
<img src="./_images/white-github.png" alt="GitHub" width="30" height="30" style="vertical-align:middle;"> GitHub  
</a>  