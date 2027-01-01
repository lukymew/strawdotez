<div align="center">

# strawdotez

**Your whole Termux setup in one command.**
Shell, packages, theme, font and shortcuts, for phone and tablet. Also works on Debian and Ubuntu (proot-distro or native).

![Termux](https://img.shields.io/badge/platform-Termux%20%7C%20Debian%20%7C%20Ubuntu-000000?logo=android&logoColor=white)
![Shell](https://img.shields.io/badge/shell-bash%20%7C%20zsh-4EAA25?logo=gnubash&logoColor=white)
![chezmoi](https://img.shields.io/badge/managed%20with-chezmoi-3b82f6)

**English** · [Português](README.pt-BR.md)

</div>

---

## Highlights

- **One command** installs everything and can be re-run safely.
- **Fast:** bash opens in about 15ms and zsh in about 30ms (measured on a phone).
- **bash and zsh** share the same aliases and functions, written once.
- **Screen profiles** for phone and tablet, switched with a command.
- **Customizable** through install questions: language, name, email, profile, shell, logo and header, and the Termux welcome message.
- **Scripts and profiles:** run ready-made or your own scripts and keep your own package profiles, all from the `straw` touch menu.
- **Backup and restore** of your dotfiles from the menu.
- **Debian and Ubuntu** (proot-distro or native) get the same aliases, functions, prompt and zsh.
- **No secrets** in the repository.

## Preview

| bash | zsh |
|------|-----|
| <img src="docs/img/bash.jpg" width="320"> | <img src="docs/img/zsh.jpg" width="320"> |

## Install

In Termux (preferably the [F-Droid](https://f-droid.org/packages/com.termux/) build):

```bash
pkg install -y chezmoi git
chezmoi init --apply lukymew/strawdotez
```

Or in one line:

```bash
curl -fsSL https://raw.githubusercontent.com/lukymew/strawdotez/main/install.sh | bash
```

Add `-s -- --defaults` after `bash` to skip the questions and use the defaults.

On the first install, existing files that would be overwritten are saved in `~/straw-backup/antes-da-instalacao/`. To bring them back: `bash ~/straw-backup/antes-da-instalacao/restaurar.sh`.

### Debian, Ubuntu and Alpine (proot-distro or native)

In Termux, create the distro once with `proot-distro install ubuntu` and enter it with `proot-distro login ubuntu`. Then, inside Debian or Ubuntu:

```bash
apt update && apt install -y curl git ca-certificates
curl -fsSL https://raw.githubusercontent.com/lukymew/strawdotez/main/install.sh | bash
```

The installer detects the system, installs chezmoi with its official installer and applies the lean setup: `.bashrc` and `.zshrc` (aliases, functions, colored prompt, fzf, zoxide and the zsh plugins) and `straw`. The Termux-only parts (extra keys, colors, font, `.termux/`) are skipped, and the Termux questions are not asked. Run `exec bash` afterwards. See [Troubleshooting](docs/TROUBLESHOOTING.md) if you run into `/data/local/tmp`, a stale cache or a wrong clock.

On **Alpine** (`proot-distro install alpine`, then `proot-distro login alpine`), the system only ships BusyBox, so install bash first:

```sh
apk add bash curl git ca-certificates
curl -fsSL https://raw.githubusercontent.com/lukymew/strawdotez/main/install.sh | bash
```

The installer then uses `apk` for chezmoi and the basic packages. The Go binaries are static and work on Alpine (musl) as they are.

To install a specific release instead of `main`, add `--version v1.2.0` (`... | bash -s -- --version v1.2.0`). A pinned install does not move with `straw update`; run the installer again to change version.

Want to read the installer before running it? See [SECURITY.md](docs/SECURITY.md#checking-the-installer-before-running-it-optional).

It asks a few questions (Enter accepts each default):

| Question | What it does |
|---|---|
| Language | `pt` or `en` (messages and notices) |
| Name for git | becomes git's `user.name` (optional) |
| Email for git | becomes git's `user.email` (optional) |
| Termux profile | `cell` (phone) or `tablet` |
| Shell | `bash` or `zsh` as the default shell |
| Logo and header | shows the logo when the terminal opens, or not |
| Termux welcome message | turns off the default message (`.hushlogin`) |

Then it installs the packages, downloads the zsh plugins and applies the settings. Open a new session to see the result.

## What you get

- **Packages:** zsh, git, neovim, micro, tmux, fzf, ripgrep, fd, bat, lazygit, eza, zoxide, gh, nodejs, python, openssh and more (the full list is in `.chezmoidata/packages.yaml`).
- **bash:** welcome logo and header, custom prompt, better history, and a hint for the right package when a command is missing.
- **zsh:** suggestions from history, syntax highlighting, completion and the same prompt as bash.
- **Tools:** `Ctrl+R` searches history with fzf and `z folder` jumps to the most used folder.
- **Handy functions:** `extract`, `genpasswd`, `his`, `xtop`, `mkcd`, network and file utilities.
- **Termux:** extra keys, colors, font and two interface profiles.

## The menu

`straw` opens a touch menu with eight tabs:

| Tab | What for |
|---|---|
| Home | update, see what changes, apply and undo |
| Status | review and apply only what you mark |
| Files | managed files, and adding one of yours |
| Scripts | run and create scripts |
| Store | packages and package profiles |
| Config | shell, theme, font, prompt, language and extras |
| Backup | create, inspect and restore copies |
| More | diagnosis, help and uninstall |

The menu never sends anything to GitHub. See the [menu guide](docs/MENU.en.md) and the [architecture](docs/dev/ARCHITECTURE.en.md).

## Day to day

| Command | What it does |
|---|---|
| `chezmoi update` | pulls and applies the latest changes from the repo |
| `chezmoi diff` | shows what would change before applying |
| `termux-modo-tablet` | enables the tablet profile |
| `termux-modo-celular` | enables the phone profile |
| `crb` | restores Termux's `bash.bashrc` if it gets corrupted |
| `straw` | touch menu (Go): home, status, files, scripts, store, config, backup and more ([guide](docs/MENU.en.md)) |
| `straw menu` | the previous text menu (fzf), kept as a fallback |
| `straw profiles` | package profiles: the project's, your own and create |
| `straw store` | shell addons: turn on and off, your own and create |
| `straw scripts` | ready-made scripts, your own (`~/Scripts`) and create |
| `straw config` | changes shell, font, theme, prompt, language and more |
| `straw install` | installs packages by name |
| `straw tools [search]` | interactive tool browser: live search, mark several, install (Go); with a search term it just lists matches |
| `straw doctor` | diagnoses the environment and package lists (Go) |
| `straw update` | pulls and applies the latest changes |

`straw tools` and `straw doctor` run in the Go `straw` binary, which `install.sh` downloads from the latest release (sha256 checked). If the download fails, the rest keeps working in bash. To build it yourself:

```sh
pkg install golang
go build -o ~/.local/share/strawdotez/bin/straw ./cmd/straw
```

`STRAW_PLAIN=1` turns the menu emojis off.

## Shell extras, scripts and profiles

All three have the same three parts: the project's own, **yours**, and **create**. In the menu, shell extras are in Config and profiles are in the Store tab, which also installs packages.

| | Project | Yours | Create |
|---|---|---|---|
| **Shell extras** (`straw store`) | addons `utils`, `net` and `ai` (shell functions) | `~/.config/strawdotez/addons/NAME.sh`, loaded by bash and zsh | `straw store new NAME` |
| **Scripts** (`straw scripts`) | `sysinfo`, `ports`, `cleanup`, `backup-config` | files in `~/Scripts` (`.sh`, `.py` or executable) | `straw scripts new NAME` |
| **Profiles** (`straw profiles`) | minimal, standard, developer and more | `~/.config/strawdotez/profiles/NAME.txt`: one package per line, `@module` includes a project module | `straw profiles new NAME` |

Turning one of your addons off renames it to `NAME.sh.off`. Turning a project addon off is saved in `addons_off` in `chezmoi.toml`. Your scripts win over project scripts with the same name.

## Layout

```text
.chezmoi.toml.tmpl          install questions
.chezmoidata/packages.yaml  package list
.chezmoidata/i18n.yaml      messages in Portuguese and English
.chezmoidata/straw.yaml     modules and profiles for `straw menu`
.chezmoidata/addons.yaml    addons of `straw store`
.chezmoiexternal.toml.tmpl  zsh plugins, fonts and themes downloaded from GitHub (pinned)
cmd/ and internal/          Go part of `straw` (menu, backup, tools, doctor)
.chezmoiscripts/            installs packages, bash.bashrc and reloads Termux
.chezmoitemplates/          reusable pieces (aliases, functions, options)
dot_bashrc.tmpl             builds ~/.bashrc (Termux or Debian/Ubuntu)
dot_local/share/strawdotez/ data for `straw` and the ready-made scripts
dot_zshrc.tmpl              builds ~/.zshrc
private_dot_termux/         Termux properties, colors and font
docs/                       documentation (start at docs/README.md)
```

## Customizing

- **Add a package:** put its name in `.chezmoidata/packages.yaml` and run `chezmoi apply`.
- **Add an alias:** edit `.chezmoitemplates/aliases_termux`.
- **Add a function:** use the matching file in `.chezmoitemplates/functions_*_termux`.
- **Add a message:** put it in `.chezmoidata/i18n.yaml` under both `pt` and `en`.
- **Change the banner title:** edit `banner_title` in `.chezmoidata/ui.yaml`, then run `chezmoi init` and `chezmoi apply`.
- **Change shell, font, color theme, prompt, language and more:** run `straw config` (menu) or `straw config set theme dracula`.
- **Pick the zsh logo:** `straw config set logo straw` (also `obscure`, `termux`, `minimal`, `none`). With `straw config set logo custom` you get `~/.config/strawdotez/logo.txt` to paste any ASCII art. The logo shows when zsh opens (rainbow with `lolcat`, blue without it) and follows the "banner" option. You can keep several logos of your own in `~/.config/strawdotez/logos/`: Config, Logo, New logo.
- **Change colors or font:** edit the files in `private_dot_termux/`.
- **Personal settings that must survive updates** (your `PATH`, aliases, `TZ`): put them in `~/.config/strawdotez/local.sh`. Bash and zsh load it and the project never overwrites it.

See [Troubleshooting](docs/TROUBLESHOOTING.md) and [Contributing](docs/CONTRIBUTING.md).

## Credits and inspirations

This project would not exist without other people's work:

- [**Dragon Bash**](https://github.com/SnowPerfectDev/Dragon-Bash) (SnowPerfectDev): base of the Termux bashrc.
- [**Gogh**](https://github.com/Mayccoll/Gogh): the Argonaut color theme.
- [**chezmoi**](https://www.chezmoi.io/): dotfile management.
- [**fzf**](https://github.com/junegunn/fzf) and [**zoxide**](https://github.com/ajeetdsouza/zoxide): search and navigation.
- [**eza**](https://github.com/eza-community/eza): a modern replacement for `ls`.
- [**zsh-autosuggestions**](https://github.com/zsh-users/zsh-autosuggestions) and [**zsh-syntax-highlighting**](https://github.com/zsh-users/zsh-syntax-highlighting): zsh plugins.
- [**Termux**](https://termux.dev/) and the [**GitHub CLI**](https://cli.github.com/).

## License

Released under the [MIT](LICENSE) license.
