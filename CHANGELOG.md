# Changelog

All notable changes to this project are documented here.
Format based on [Keep a Changelog](https://keepachangelog.com/).

## [Unreleased]

### Added
- Store, Profiles and Scripts are now screens inside the Go menu (tap an item, then confirm). Creating and editing still open your editor. Every tab has "Back" and "Quit" at the bottom, and Home no longer shows the git name and email.
- Settings inside the Go menu (language, shell, theme, font, logo, prompt, profile, banner, welcome message), with a backup before applying. Emojis in the Go screens are now off by default and can be turned on there. "Menu theme" changes only the colors of the straw screens; "Termux theme" changes the terminal.
- The logo choice now also applies to the Termux bash.
- Backup tab in the Go menu: save the files chezmoi manages (plus `chezmoi.toml`), list and restore them (the current state is saved first). A backup is also made before opening Config or Store from the menu. The last 10 are kept in `~/.local/share/strawdotez/backups`.
- The Go home screen is now a tabbed menu (Home, Tools, Store, Profiles, Scripts, Config, More): tap a tab or use ←/→. Tools opens inside it, Home shows the environment, git user and a read-only "See what changes" (`chezmoi diff`) button, and wide screens get two panes. Short screens (landscape with the keyboard open) use a compact layout.
- Touch in the Go screens (home and Tools): tap to open or mark, swipe to scroll, "Back" and "Install" buttons (install asks for a second tap). Tapping the search line opens the keyboard. `STRAW_NO_MOUSE=1` turns it off. The screens no longer flicker on redraw or when the keyboard opens and closes. Tools opens faster (one package query instead of one per tool).
- Logo in zsh: pick it with `straw config set logo NAME` (`obscure`, `straw`, `termux`, `minimal`, `none`) or use your own ASCII art with `custom` (`~/.config/strawdotez/logo.txt`). It follows the "banner" option; rainbow with `lolcat`, blue without it.

## [1.9.0] - 2026-12-10

### Added
- Alpine support (proot-distro or native): the installer installs bash, git, curl and chezmoi with `apk`, the basic packages come from `packages.yaml` (`alpine:`), and the same lean `.bashrc` and `.zshrc` as Debian/Ubuntu apply.
- CI job `containers`: runs the installer in clean Debian 12, Ubuntu 24.04 and Alpine 3.20 containers.

### Changed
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
