#!/usr/bin/env bash
# desc.pt: Limpa o cache de pacotes (pergunta antes)
# desc.en: Clean the package cache (asks first)
set -u
if command -v pkg >/dev/null 2>&1 && [ -n "${PREFIX:-}" ]; then
    cache="$PREFIX/var/cache/apt"; clean=(pkg clean)
elif command -v apt-get >/dev/null 2>&1; then
    cache=/var/cache/apt; clean=(apt-get clean)
else
    echo "no supported package manager" >&2; exit 1
fi
printf 'Cache: %s\n' "$(du -sh "$cache" 2>/dev/null | cut -f1)"
read -r -p "Limpar? [y/N] " a
case "$a" in [yYsS]*) "${clean[@]}" && echo ok ;; *) echo "cancelado" ;; esac
