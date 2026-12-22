# Troubleshooting

Português: [TROUBLESHOOTING.pt-BR.md](TROUBLESHOOTING.pt-BR.md)

Start with `straw doctor`. It checks the environment and the packages and exits with an error if something is wrong.

## `straw: command not found` or an unknown subcommand
The files were not applied yet. Run:

```
chezmoi init -S ~/strawdotez && chezmoi apply -S ~/strawdotez
```

Then open a new session (or run `reload`).

## `straw doctor` or `straw tools` says the binary is missing
The `straw` binary could not be downloaded (offline, or the release has no binary for your architecture). Everything else keeps working in bash. To try again, run `straw update` or the installer, or pin a version:

```
bash install.sh --version vX.Y.Z
```

## Emojis look broken
Use a font with emoji support, or turn them off for one command:

```
STRAW_PLAIN=1 straw
```

## `straw tools` looks wrong on a small terminal
Use the plain list, without the interactive screen:

```
STRAW_UI_SIMPLE=1 straw tools
```

## A package is reported as missing after you installed it
Run `pkg update` and then `straw doctor` again. A package only counts as installed when dpkg says `install ok installed`.

## `Permission denied` when writing to `/tmp`
Termux has no writable `/tmp`. Use `$TMPDIR` instead.

## My `termux.properties` changed
Before overwriting it, the setup saves your version to `~/.termux/termux.properties.bak`. Compare the two, then run `termux-reload-settings`.

## The menu opens at the wrong size
The `fzf` menu uses half of the screen at the bottom. Change it in `FZF_DEFAULT_OPTS` (file `env_common`) if you prefer another size.

## `pkg` fails with 429 or `CANNOT LINK EXECUTABLE`
The Termux mirror is out of sync or rate-limited. Run `termux-change-repo`, pick the main repository and a single mirror (for example `packages.termux.dev`), then `pkg update && pkg upgrade`.

## `straw doctor` or `straw tools` dies with `bad system call`
Older versions (before v1.4.1) crash on Android devices that block the `faccessat2` call. Install again to get the fixed binary: `curl -fsSL https://raw.githubusercontent.com/lukymew/strawdotez/main/install.sh | bash`.

## Debian/Ubuntu: `open /data/local/tmp/...: no such file or directory`
In proot the temporary folder inherited from Android does not exist. Versions from v1.5.1 set it for you. On an older install run `export TMPDIR=/tmp` and apply again (`chezmoi apply`).

## The installer I ran is an old copy
`raw.githubusercontent.com` caches files for a few minutes after a push. Add a throwaway parameter to bypass it: `curl -fsSL "https://raw.githubusercontent.com/lukymew/strawdotez/main/install.sh?$(date +%s)" | bash`.

## Debian/Ubuntu: the clock in the prompt is 3 hours off
proot does not know your time zone and uses UTC. Put it in your personal file so updates never overwrite it: `mkdir -p ~/.config/strawdotez && echo 'export TZ="<-03>3"' >> ~/.config/strawdotez/local.sh` (that is Brasília time; use a name like `America/Sao_Paulo` if `tzdata` is installed).

## chezmoi asks `.zshrc has changed since chezmoi last wrote it`
You edited a file the project manages. Choose `diff` to see your lines, then move them to `~/.config/strawdotez/local.sh` (bash and zsh load it and it is never overwritten) and answer `overwrite`.

## `straw config` shows an old version of a profile or file
`straw config` and `chezmoi update` use `~/.local/share/chezmoi`, not a clone such as `~/strawdotez` where you develop. Push your changes and run `chezmoi update`, or use `chezmoi apply -S ~/strawdotez`.

## The extra keys appear at the top with a gap above the keyboard
It can happen with `fullscreen = true` together with `use-fullscreen-workaround = true` in `termux.properties`. Try setting both to `false` and run `termux-reload-settings`.

## Still stuck?
Open an issue with the output of `straw doctor` and `straw version`. Never paste tokens, keys or e-mails. See [SECURITY.md](SECURITY.md).
