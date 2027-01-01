# The `straw` menu

Português: [MENU.md](MENU.md)

Run `straw`. Everything works by touch (tap and swipe) and by keyboard (arrows and Enter).

## Tabs

| Tab | What it does |
|---|---|
| Home | Everyday buttons (below) |
| Status | Files that differ from what chezmoi stores: see the difference, mark and apply |
| Files | Managed files by folder; view them and add one of yours |
| Scripts | Project scripts and your own: run and create |
| Store | Packages (search, areas, preview before installing) and package profiles |
| Config | Look, behavior, emojis, swipe, advanced options and shell extras |
| Backup | Create, inspect, restore, delete, export and import copies |
| More | Diagnosis, Update, shell extras, How to use, Help and Uninstall |

## Home

| Button | What it does |
|---|---|
| Update | Downloads the new project version and applies it |
| See what changes | Only shows what would change |
| Apply | Writes the project files into your HOME |
| Undo | Goes back to the last backup |
| Packages | Opens the Store |
| Help | Version and help |
| Quit | Closes the menu |

Update, Apply and Undo ask for a second tap and make a backup first. Update and Apply only touch files managed by chezmoi. Undo restores the whole copy, including `~/Scripts` and `~/.config/strawdotez`.

## Status and Files

- With 8 files or more there is **Search files** (or the `/` key). In Files the search covers every folder; **Clear** (or Esc) returns to the list.
- In **Status**, the dot marks a file (Space on a keyboard). **Preview** and **Apply** then show at the top.
- A file changed on the device is never overwritten without asking: **Overwrite**, **Skip**, **Overwrite all** or **Cancel**.
- Opening a changed file in Status offers to keep the device version in your dotfiles (`.tmpl` templates excluded).
- In **Files**, **Add file** starts managing a setting of yours. It offers hidden text files in HOME and `~/.config`, leaving out anything that looks like a password or key.

Nothing here is sent to GitHub.

## Config

Tap a button to cycle its value, then **Apply**. A backup is made first. Themes and fonts also have **‹** and **›**.

- **Look:** shell, Termux theme, font, logo, prompt, language, device profile (phone or tablet), menu theme and Store layout.
- **Behavior:** banner, Termux welcome message and keyboard on open.
- **Extras:** emojis (off by default).
- **Swipe per tab:** move the selection or just scroll.
- **Advanced:** indicators (RAM and tab load time) and preloading Status. Both off by default.
- **Shell extras:** turn groups of functions on and off.

## Backup

Every change made from the menu first copies the managed files and your choices; the 10 newest are kept on the device. Restore and Delete ask for a second tap.

The backup also includes `~/.config/strawdotez` (addons, profiles, logo and `local.sh`) and `~/Scripts`. **Restore** brings them back to the copy's version; the current state is saved first, and files created later are not deleted.

### Moving to another device

1. On the source device, tap **Export** at the bottom of the Backup tab (second tap required). The latest copy becomes a `strawdotez-backup-DATE.tar.gz` file in Downloads (run `termux-setup-storage` once; otherwise it stays in HOME).
2. Send the file to the other device and put it in Downloads.
3. There, **Import** adds it to the list. Nothing changes until you tap **Restore**. Only the files a backup has are accepted; others are ignored, including `~/Scripts` and `~/.config/strawdotez` (copy those separately), and the device keeps its phone or tablet profile. Import only files you exported yourself.

The file holds your dotfiles (including your git name and e-mail), `~/Scripts` and `~/.config/strawdotez`, which may contain passwords: delete it from Downloads afterwards. Over 20 MB, the menu warns you and exports without those two folders. The device profile (phone or tablet) travels too; change it in Config if needed.

## Wide screens

On a tablet, Status, Files and Backup show the list on the left and the highlighted file on the right.

## Uninstall

At the end of **More**. It backs up to `~/straw-backup` and asks three times. It removes the `straw` command and menu, and `chezmoi apply` does not bring them back (run the installer again to reinstall); Termux settings, logos, theme, font and backups stay. Files you had before installing are not recovered.

To come back: `chezmoi apply` then `straw update`, or run the installer again.
