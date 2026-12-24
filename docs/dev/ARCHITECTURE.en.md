# Architecture

Português: [ARCHITECTURE.md](ARCHITECTURE.md). The file-by-file map is in [CODIGO.md](CODIGO.md) (Portuguese).

```text
              GitHub (repository and releases)
                  |                     |
        install.sh / straw update   straw binary
                  v                     |
 chezmoi: templates + .chezmoidata      |
      |                  |              |
      v                  v              v
 ~/.bashrc, ~/.zshrc,  straw.json  ->  straw in Go (menu)
 ~/.termux/            messages.sh ->  straw in bash (plan B)
```

Three parts:

1. **Shell setup:** templates that chezmoi turns into the files in HOME.
2. **`straw` in Go:** the menu and the `doctor` and `tools` commands.
3. **`straw` in bash:** install, update, scripts, profiles and addons, and the fallback when there is no binary.

## Principles

1. chezmoi dictates the names at the repository root.
2. Installation stays in bash: it runs before anything else exists.
3. New features only in Go; bash gets bug fixes.
4. Users do not need to know chezmoi.
5. The menu never sends anything to GitHub.

## Menu layers

```text
cmd/straw        wires dependencies and runs what the screen asks for
internal/ui      draws and interprets touch and keys
internal/app     reads and writes on the device, calls chezmoi
internal/proc    the only place that runs programs
```

The screen never runs commands or writes files, so tests use fakes. Every change is preceded by a backup and a second tap. There are no external Go dependencies, and the screen redraws only what changed.

## From a tap to an action

Each screen records touch zones while drawing. `App.Update` decides by the zone id and returns an `Action`, which the loop in `app_run.go` executes.

## Data

The source is `.chezmoidata/`. chezmoi generates `straw.json` (Go) and the `.tsv` files and `messages.sh` (bash). The menu reads the **installed** data, so new text shows only after `chezmoi update`.

## Releases

The owner runs `gh release create`; the workflow attaches both Linux binaries, `install.sh` and `SHA256SUMS`, with provenance attestation. `straw update` downloads the latest binary and checks its sha256.
