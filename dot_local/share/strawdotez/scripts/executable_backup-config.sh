#!/usr/bin/env bash
# desc.pt: Backup local das suas configs (chezmoi, straw, Scripts, .termux, .bashrc)
# desc.en: Local backup of your configs (chezmoi, straw, Scripts, .termux, .bashrc)
set -eu
out="$HOME/straw-backup-$(date +%Y%m%d-%H%M%S).tar.gz"
items=()
for p in .config/chezmoi .config/strawdotez Scripts .termux .bashrc .zshrc; do
    [ -e "$HOME/$p" ] && items+=("$p")
done
( umask 077; tar -C "$HOME" -czf "$out" "${items[@]}" )
printf 'Backup: %s\n' "$out"
echo "Contém seu nome e e-mail do git: não publique este arquivo. / Contains your git name and email: do not publish it."
