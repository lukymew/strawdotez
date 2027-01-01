# Changelog

All notable changes to this project are documented here.
Format based on [Keep a Changelog](https://keepachangelog.com/).

## [Unreleased]

### Changed
- Export now writes to `~/straw-backup`, readable only by you, instead of Downloads. Import looks there, in Downloads and in HOME, and skips exports of this device's own copies.

### Fixed
- A package that fails to install is no longer reported as success: the installer and `straw install` exit with an error, and the next apply tries again.
- Before writing over `bash.bashrc` or `termux.properties`, a copy goes to `~/straw-backup/copias`; if you edited the file, you are asked first, and without a terminal it is left as it is.
- Running the installer again now updates the installed copy, or switches to `--version`. Local changes in that copy are never discarded.
- On Linux without root, changing the default shell no longer waits for a hidden password.
- `straw` (bash and Go) no longer detects the system on its own: it reads what chezmoi detected.
- Backups now include `~/.config/strawdotez` (with `local.sh`) and `~/Scripts`. Export warns and leaves them out when the copy is over 20 MB.
- `straw config` in the terminal makes a backup before changing an option; without a backup nothing changes.
- After uninstalling from the menu, `chezmoi apply` no longer brings the program back.
- A git name or e-mail with `#` or `;` is no longer cut.
- `straw config set name` and `email` now change what git uses.

## [1.13.0] - 2027-01-01

### Added
- The installer saves your existing files to `~/straw-backup/antes-da-instalacao` before the first apply, with a `restaurar.sh` to bring them back.

### Fixed
- The package store on Linux shows the right install command (`apt install` or `apk add`).
- When a download fails during install, the message now says so instead of blaming the backup.
- Importing a backup only accepts the files a backup should have; from `chezmoi.toml` only the choices, keeping this device's profile.
- Changing theme or font without internet no longer deletes the current one: the change is undone.

## [1.12.0] - 2026-12-24

### Added
- Search by name in the Status and Files lists.
- Export and Import on the Backup tab, to move a backup to another device as a single file, without GitHub.

### Changed
- Documentation updated to match the current menu, with the architecture and a file-by-file map.

## [1.11.5] - 2026-12-24

### Changed
- The Source tab gave its place to Scripts, which left the More tab.

### Removed
- The GitHub projects segment of the Store.
- The tool commands screen: it repeated entries that More and the tabs already have.
- Entries that opened the old bash menu: All settings and Text menu in More, and Name and email in Config. `straw menu` and `straw config` still work in the terminal.

## [1.11.4] - 2026-12-24

### Changed
- A file already previewed is not read from chezmoi again while the tab is open, so moving back and forth is instant.

### Removed
- GitHub tools in the menu: Pull, Commit, Push and History on the Source tab, the SSH key item in More and the Commit and Push option in Config. `straw update` still brings new versions.

## [1.11.3] - 2026-12-24

### Changed
- Phones also show an opened file inside the box, with line numbers and long lines wrapped.
- Apply no longer drops to the terminal: for a file changed on the device, the menu asks (Overwrite, Skip, Overwrite all, Cancel) with the difference on screen. Pending scripts still run in the terminal.
- Store: with packages marked, Preview and Unmark all stay fixed at the bottom.

## [1.11.2] - 2026-12-24

### Changed
- The menu has eight tabs: Sync became the marks on Status (tap the dot, then Apply) and Tools moved into More.
- Wide screens (tablet): the file on the right comes in a box with colored code and follows the highlighted item, folders included.

## [1.11.1] - 2026-12-23

### Added
- Source tab: Pull, Commit, Push and History of the dotfiles without leaving the menu.
- Profiles: tapping a package inside a profile shows what it is and installs only that one.

### Changed
- File tabs on wide screens (tablet): the list on the left, the file on the right.
- Store, Packages: the Clear button is now Unmark all.
- Config on wide screens (tablet): the boxes stay in a narrower column in the middle.
- Backup, View files: folders open and close in place (those with changes start open); the tapped file is highlighted; on wide screens the list is on the left and the file on the right, with the old version first; changes come with the lines around them.
- Opening a file of a backup is faster: the backup is read once.
- Turning a shell add-on on or off stays in the menu with a short notice; the terminal only shows up on errors or questions.

### Fixed
- Backup: the border next to the Delete button is no longer misaligned.

## [1.11.0] - 2026-12-23

### Added
- A hint line above the footer says what a tap does; while something waits for confirmation it becomes a Cancel button.
- A short, skippable introduction on the first run (More, How to use, shows it again).
- The title bar shows the installed version.
- Several logos of your own: Config, Logo opens the list with a preview; New logo opens your editor. Saving it empty deletes it.
- zsh also shows the header lines under the logo, sized to the screen (bash already had them).
- Add a file: Files tab can put a small config file of this device into the dotfiles.
- Save into dotfiles: on the Status tab, keep the device version of a changed file (not for templates).

### Fixed
- Cancel no longer leaves the neighbor button highlighted.

## [1.10.1] - 2026-12-23

### Added
- Backup: while Restore or Delete waits for the second tap, the other button becomes Cancel.
- `bash scripts/simular.sh [termux|linux]`: installs into a temporary folder as on Termux and on plain Linux, and drives the menu.

### Fixed
- With fzf older than 0.48 (Debian, Ubuntu), bash and zsh no longer print `unknown option` on start; the distro key bindings are used.

## [1.10.0] - 2026-12-23

### Removed
- The `straw-ui` binary. `straw doctor` and `straw tools` run in `straw`; `straw update` and the installer delete the old `~/.local/bin/straw-ui` once the new binary is in place.

### Added
- Optional indicators (Config, Advanced options, off by default): the footer shows the menu's RAM use and how long the tab took to open.
- Config has ‹ and › arrows to go back and forward through the Termux and menu themes and the fonts.
- Advanced option (off by default): load the Status list in the background when the menu opens.
- Backup has a View files button on each copy, with the size and line count of each file, and marks what changed or is missing now; tap a file (▸) to see inside. Changed files have Changes (differing lines, side by side on wide screens) and Contents tabs.
- Profiles show a colored mark: all installed (✔) or partly installed (◐); installed packages are green inside.
- Tapping a profile expands it in place and lists what it installs.

### Changed
- Swiping moves the highlight in Packages (every view), Projects and More.
- Config lets you choose, tab by tab, whether swiping moves the highlight or only scrolls the screen (Backup scrolls by default).
- The Termux theme preview is larger: sample commands and all 16 colors, right below the theme button. It follows the theme you are choosing, before Apply.
- Package profiles live in Store, next to Packages and Projects (no longer in More).

### Fixed
- On Android, backup times are shown in the phone's time zone instead of UTC.
- The theme preview now appears for themes that write colors as `key: value` (Gruvbox, Material).
- No emoji is shown with the emoji option off: the bash menu now reads the same setting, and ⚙ ⚠ ✅ ⚪ ➕ are filtered too.

### Performance
- The menu reads each file once per screen instead of on every touch, and measures text without regular expressions; the `straw` binary is about 250 KB smaller.

### Added
- The menu follows the prototype: a title bar, a thin status bar, the theme background covering the whole Termux window, ten tabs, "Back" and a title on each screen.
- Status, Files, Source and Sync tabs, backed by chezmoi. Sync applies only the marked files, after a backup.
- Store: Packages (search, areas, preview before installing) and Projects (curated GitHub list or URL). Three layouts: list (default), short list and boxes.
- Config: groups that open and close, a preview of the Termux colors, an editor for your own logo, "keyboard on start" and a fixed Enter button.
- Menu themes with their own background and colors: Argonaut, Dracula, Gruvbox (dark and light), Nord, Solarized (dark and light), Tomorrow Night, Material, Zenburn, Ubuntu and Matrix.
- More: GitHub SSH key and uninstall (backup in `~/straw-backup` and three confirmations; your settings stay).
- Backups can be deleted from the menu.
- `docs/MENU.md`, a guide to the menu.
- Maintenance docs for people and AI assistants: `AGENTS.md`, `docs/dev/GUIA-IA.md`, `DECISOES.md` and `CODIGO.md`.

### Changed
- The package list moved to the Store tab, with the search on top.
- The Tools tab now lists straw and chezmoi commands.
- Swiping moves the highlight in Config, Backup, Store, file lists and Tools.
- Documentation reorganized: developer files in `docs/dev/`, screenshots in `docs/img/`.
- `chezmoi status`, `diff` and `apply` are much faster: the menu texts are no longer looked up through a separate template for each message.

## [1.9.0] - 2026-12-22

### Added
- New tabbed menu in Go (`straw`): Home, Tools, Store, Profiles, Scripts, Config, Backup and More, by touch (tap and swipe) or keyboard (←/→, ↑/↓, Enter). Every tab has "Back" and "Quit". Wide screens get two panes; landscape with the keyboard open uses a compact layout.
- Backup tab: saves the files chezmoi manages (plus `chezmoi.toml`), lists and restores them (the current state is saved first). A backup is also made before changing settings or addons from the menu. The last 10 are kept.
- Settings in the menu: language, shell, Termux theme, font, logo, prompt, profile, banner and welcome message, plus a "Menu theme" that only changes the colors of the menu.
- "See what changes" on Home runs `chezmoi diff`.
- Logo choice for zsh and the Termux bash (`obscure`, `straw`, `termux`, `minimal`, `none` or your own with `custom`).
- Alpine support (proot-distro or native): the installer installs bash, git, curl and chezmoi with `apk`, the basic packages come from `packages.yaml` (`alpine:`), and the same lean `.bashrc` and `.zshrc` as Debian/Ubuntu apply.
- CI job `containers`: runs the installer in clean Debian 12, Ubuntu 24.04 and Alpine 3.20 containers.
- `scripts/testar.sh`: checks for errors and measures speed on the device.

### Changed
- Emojis in the menu are now off by default (turn them on in Config).
- Tools opens faster (one package query instead of one per package).
- The installer now ends with a summary (profile and shell) and four next steps.

## [1.8.1] - 2026-12-10

### Removed
- `backup-bashrc` and `restore-bashrc` from the Termux `.bashrc`: chezmoi and git already keep the history of the file.

### Changed
- Termux no longer starts in full screen: both profiles (phone and tablet) now set `fullscreen = false` and `use-fullscreen-workaround = false`. A test keeps it that way.
- The terminal bell no longer beeps or vibrates: both profiles set `bell-character = ignore` (the tablet used `beep`). A test keeps it that way.

## [1.8.0] - 2026-12-01

### Changed
- Home screen (Go): new "Version and help" item. "Install a package by name" left the bash menu (it lives in Tools).
- Store leaves the menus (Go home screen and `straw menu`). The `straw store` command and the addons keep working; the screen may be removed later.
- Installing a package by name moved into Tools (Go): search in the catalog; when nothing matches, Enter searches the package manager (`apt-cache` or `apk`) and lists the results; with no result, Enter installs the typed name directly.

## [1.7.0] - 2026-12-01

### Added
- `cmd/straw`: skeleton of the single Go binary, with the home screen (Tools, Profiles, Store, Scripts, Settings). Screens not yet ported call the bash `straw`.
- The release publishes `straw-linux-<arch>` (sha256 and provenance attestation). `install.sh` and `straw update` download it to `~/.local/share/strawdotez/bin/straw`, checking the checksum. A release without the binary is skipped silently, and a failed download only warns: bash keeps working. The bash script runs the binary when `~/.local/share/strawdotez/bin/straw` exists (`STRAW_NO_BIN=1` disables it).

## [1.6.1] - 2026-11-30

### Added
- `straw profiles`: your own package profiles (`~/.config/strawdotez/profiles/NAME.txt`, with `@module` to include project modules), with create, edit and install, also in the menu.
- `~/.config/strawdotez/local.sh` is now loaded on Termux too (personal PATH, aliases, etc.).

## [1.6.0] - 2026-11-30

### Added
- `straw store`: addons for the shell (`utils`, `net`, `ai`) that you can turn on and off, plus your own addons (`~/.config/strawdotez/addons/*.sh`) and a create option.
- `straw scripts`: ready-made project scripts (`sysinfo`, `ports`, `cleanup`, `backup-config`), your own scripts (`~/Scripts`) and a create option.
- Both are in the `straw menu`.
- Debian/Ubuntu: `~/.config/strawdotez/local.sh` for personal settings (for example `TZ`), never overwritten.

### Fixed
- Debian/Ubuntu in proot: `TMPDIR=/tmp` so chezmoi can write its scripts.
- Tablet profile: 10 keys per row (`SHFT` instead of `SHIFT`) so labels no longer wrap.

## [1.5.1] - 2026-11-30

### Added
- Ubuntu/Debian now get the same aliases, functions, colored prompt and zsh (with plugins) as Termux; `straw config set shell zsh` works there too.
- `~/.config/strawdotez/local.sh` is loaded by bash and zsh on Debian/Ubuntu for personal settings (for example `TZ`); it is never overwritten.

### Fixed
- Debian/Ubuntu in proot: the installer and `.bashrc` set `TMPDIR=/tmp` so chezmoi can write its scripts.
- Tablet profile: 10 keys per row (`SHFT` instead of `SHIFT`) so labels no longer wrap.

## [1.5.0] - 2026-11-26

### Added
- Debian and Ubuntu support (native or via proot-distro): the installer detects the environment (`target`), installs chezmoi with the official installer, and applies a lean bash setup (`.bashrc`, `straw`, aliases, fzf and zoxide). Termux-only parts (`.termux`, zsh plugins, fonts, themes) are skipped. Alpine is still refused.

## [1.4.4] - 2026-11-26

### Added
- Four new Nerd Fonts (Cascadia Code, Source Code Pro, Iosevka Term, Ubuntu Mono) and four new color themes (Gruvbox Light, Material, Zenburn, Ubuntu), all pinned by sha256.
- `straw` and `straw version` now tell you when a newer release is available (checked at most once a day, silent on failure; disable with `STRAW_NO_UPDATE_CHECK=1`).

## [1.4.3] - 2026-11-26

### Changed
- Tablet `termux.properties` profile now mirrors the phone profile (2 rows, 10 keys each) with extra keys (HOME, SHFT, `/` and `-` popups), `extra-keys-style = all`, and no soft keyboard on startup.

## [1.4.2] - 2026-11-25

### Changed
- `straw update` now also updates the `straw-ui` binary from the latest release (checked by sha256). A pinned install (`--version`) keeps its binary.
- Tablet `termux.properties` profile reworked: now includes everything from the phone profile, plus a 2-row extra-keys layout (SHIFT, FN, INS, PASTE, popups for `|` and `exit`), vim and tmux macro alternatives, and hardware-keyboard shortcut notes. New `tests/properties.bats` validates both profiles.

## [1.4.1] - 2026-11-25

### Fixed
- `straw-ui` no longer crashes with "bad system call" on Android devices that block the `faccessat2` syscall (`straw doctor` and `straw tools` now find programs without it).
- Changing the device profile no longer shows a false "saved to termux.properties.bak" notice; the backup is only made when you edited the file yourself.
- Changing the theme or font with `straw config` no longer makes chezmoi ask whether to overwrite the file.

## [1.4.0] - 2026-11-25

### Added
- `straw config`: menu and commands (`list`, `get`, `set`) to change language, default shell, font, device profile, banner, welcome message, name and e-mail, then apply.
- Default shell choice (bash or zsh) in the installer and in `straw config`.
- Font choice: JetBrains Mono, Fira Code, Hack and Meslo (Nerd Fonts), pinned by tag and sha256.
- Color themes (Dracula, Solarized Dark and Light, Gruvbox Dark, Nord, Tomorrow Night) in `straw config`, pinned by tag and sha256.
- Optional Starship prompt: `straw config set prompt starship` installs it and turns it on for bash and zsh.
- A short description for each tool in `straw tools` (list and interactive screen); the search also looks in it.
- Release binaries now carry a build provenance attestation: `gh attestation verify straw-ui-linux-arm64 --repo lukymew/strawdotez`.
- Tests for the `straw-ui` download in `install.sh` (good checksum, bad checksum, missing files) and for `command_not_found`.
- `docs/TROUBLESHOOTING.md` (English and Portuguese), `CONTRIBUTING.md` and issue and PR templates.

### Fixed
- zsh `command_not_found` now gives the same hints as bash (one shared template).
- The Alpine `php` package is now `php83` (there is no plain `php`).

## [1.3.0] - 2026-11-25

### Added
- `straw tools`: interactive tool browser written in Go with the standard library only (live search, mark several, install, resizes with the screen, restores the terminal on failure). With a search term it just lists the matches.
- `install.sh --version vX.Y.Z` (or `STRAW_VERSION`) installs a pinned release and downloads `straw-ui` from the same release.
- `SECURITY.md` (English and Portuguese): secrets policy, what the setup changes on the device, how to check the installer and how to report a vulnerability. The release also publishes `install.sh` and its sha256.
- `docs/REVIEW.md`: code review with 21 findings and what was fixed.
- `tests/functions.bats` (15 tests for the shell functions) and 13 tests for `straw`, all run in CI.
- `scripts/setup-dev.sh` (turns on the pre-commit hook) and `.chezmoidata/ui.yaml` (`banner_title` for the header).
- `check-i18n.py` now checks that `%s`/`%d` match between pt and en and bans `$` and backticks in `straw_*` messages; `ci-check.sh` validates `straw.json` and cleans up after itself.

### Changed
- `allow-external-apps` is now off by default in `termux.properties`.
- zsh plugins are pinned to a version with a sha256 checksum instead of following the main branch.
- GitHub Actions are pinned by commit hash.
- `LANG` follows the language chosen at install (`pt_BR.UTF-8` or `en_US.UTF-8`).
- `HISTCONTROL=ignoreboth` in bash (commands starting with a space are not saved), like zsh.
- `setopt CORRECT` removed from zsh.
- `llm` and `llm-server` use the Termux `llama-cpp` package when present, or the binaries in `~/llama-bin`, and no longer export `LD_LIBRARY_PATH`.
- `battery`, `wifi`, `ports`, `listen` and `tb` tell you which package to install when it is missing; `timer` works without `termux-notification`.
- Before overwriting `termux.properties`, your edits are saved to `termux.properties.bak`.
- A package only counts as installed when dpkg says `install ok installed`.

### Fixed
- `genpasswd` and `genpin` no longer print "Broken pipe" when SIGPIPE is ignored (it broke the tests in CI).
- `clone` uses `--` before the URL; `rsfile` treats the search text literally.
- `@ip-locator` and `whatismyip` use HTTPS.

### Removed
- Dangerous aliases `rmrf` and `iptablesflush`, and `cve` (`searchsploit` does not exist in Termux).

## [1.2.0] - 2026-11-25

### Added
- `straw` command: `straw menu` (tools by module and tool profiles, with fzf), `straw update`, `straw version`, `straw help`.
- Modules and profiles in `.chezmoidata/straw.yaml`, with package lists per environment (Termux, Debian/Ubuntu/Kali, Alpine).
- Focused modules (C/C++, Go, Rust, web, network, pentest, privacy, media, editors) and more profiles (developer, networking, pentest, creator).
- Back button and quit in the menu; `straw install <package>` to install any package by name.
- Go part (`cmd/straw-ui`, `internal/`) that completes the bash `straw` without replacing it: `straw doctor` (environment, required tools, PATH and whether each module package exists in the package manager; exit code 1 on failures) and `straw tools [search]` (grouped, searchable list with installed marks).
- `straw.json`, generated by chezmoi with the language already resolved, is the data the Go part reads.
- Emojis in the menu (main menu, tool modules, profiles, back) with `STRAW_PLAIN=1` to turn them off; tool modules grouped as CLI, dev and network.
- "Search tools (Go)" entry in `straw menu`.
- CI job for Go (`gofmt`, `go vet`, `go test`).
- Release workflow: publishing a release builds `straw-ui` for arm64 and amd64 and attaches the binaries and `SHA256SUMS`.
- `install.sh` downloads `straw-ui` from the latest release and checks its sha256; if that fails it keeps going with bash only.

### Fixed
- Removed packages that do not exist in Termux (`hydra`, `sqlmap`, `mtr`) from the Termux lists.
- Menu opens with the first option on top (`--layout=reverse`) and a compact height.

## [1.1.0] - 2026-11-25

### Added
- GitHub Actions CI: renders every template in pt and en, checks syntax (`bash -n`, `zsh -n`, `shellcheck`) and runs the secret scan (gitleaks).
- `scripts/check-i18n.py`: checks that pt and en have the same messages.
- `scripts/bench.sh`: measures shell startup against a time budget.
- Pre-commit hook (`.githooks/pre-commit`) that blocks commits with tokens or private keys.
- `CHECKLIST.md`: what to update for each kind of change.

## [1.0.0] - 2026-11-25

First stable release.

### Added
- One-command install for Termux with chezmoi, safe to re-run.
- Install questions: language (pt/en), git name and email, phone/tablet profile, logo and header, Termux welcome message.
- bash and zsh sharing the same aliases and functions, with fzf and zoxide.
- Package list in `.chezmoidata/packages.yaml`, with a notice for packages that fail to install.
- One-line installer (`install.sh`) with a `--defaults` mode.
- Messages in Portuguese and English, with fallback when a translation is missing.
- README in English and Portuguese, with screenshots, and MIT license.
