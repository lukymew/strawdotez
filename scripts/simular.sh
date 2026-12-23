#!/usr/bin/env bash
# Instala o strawdotez numa pasta temporária, como no Termux e como num Linux comum,
# e usa o menu. Não toca na sua HOME nem instala pacotes. É uma imitação: não testa
# o Android de verdade (toque, fuso, permissões, pkg).
# Uso: bash scripts/simular.sh [termux|linux]   (sem nada, os dois)
set -u
REPO="$(cd "$(dirname "$0")/.." && pwd)"
CZ="${CHEZMOI:-chezmoi}"
work="$(mktemp -d)" || exit 1
trap 'rm -rf "$work"' EXIT
falhas=0

check() { # nome, comando...
    local nome="$1"; shift
    if "$@" >"$work/log" 2>&1; then
        echo "  OK      $nome"
    else
        echo "  FALHOU  $nome"; tail -n 15 "$work/log"; falhas=$((falhas + 1))
    fi
}

# o shell tem que abrir sem reclamar (os avisos de "sem terminal" são daqui, não dele)
abre() {
    "$@" >"$work/shell" 2>&1 || { cat "$work/shell"; return 1; }
    ! grep -E 'command not found|unknown option|syntax error|No such file|bad substitution|parse error' "$work/shell"
}

command -v "$CZ" >/dev/null 2>&1 || { echo "Falta o chezmoi."; exit 1; }
go build -C "$REPO" -o "$work/straw" ./cmd/straw || exit 1

simula() { # termux|linux
    local H="$work/$1" alvo=debian prefixo=/usr
    [ "$1" = termux ] && { alvo=termux; prefixo=/data/data/com.termux/files/usr; }
    mkdir -p "$H"
    # roda um comando como se fosse o aparelho: HOME vazia e só o que importa do ambiente
    no() { env -i HOME="$H" PATH="$PATH" TERM=xterm-256color PREFIX="$prefixo" STRAW_TARGET="$alvo" "$@"; }

    echo "== $1"
    check "instalação" no "$CZ" init -S "$REPO" --promptDefaults
    check "arquivos aplicados" no "$CZ" -S "$REPO" apply --exclude=scripts,externals --force
    check "bash abre" abre no bash --rcfile "$H/.bashrc" -i -c "exit 0"
    command -v zsh >/dev/null 2>&1 && check "zsh abre" abre no zsh -i -c "exit 0"
    check "straw help" no bash "$H/.local/bin/straw" help
    check "straw config list" no bash "$H/.local/bin/straw" config list
    check "straw profiles list" no bash "$H/.local/bin/straw" profiles list
    check "menu: todas as abas e um backup" no python3 -I "$REPO/scripts/simular-menu.py" "$work/straw" "$H"
}

case "${1:-todos}" in
    termux | linux) simula "$1" ;;
    todos) simula termux; simula linux ;;
    *) echo "Uso: bash scripts/simular.sh [termux|linux]"; exit 2 ;;
esac

[ "$falhas" = 0 ] && echo "TUDO OK" || { echo "$falhas falha(s)."; exit 1; }
