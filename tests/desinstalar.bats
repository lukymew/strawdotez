#!/usr/bin/env bats
# Depois de desinstalar pelo menu, o apply não pode trazer o programa de volta. Usa o chezmoi de verdade
# numa HOME temporária, com o alvo Termux e sem rodar os scripts. Precisa de internet na primeira aplicação.

REPO="$BATS_TEST_DIRNAME/.."

setup() {
    command -v chezmoi >/dev/null 2>&1 || skip "chezmoi não instalado"
    T="$BATS_TEST_TMPDIR"
    mkdir -p "$T/home/.local/share"
    export HOME="$T/home" PREFIX=/data/data/com.termux/files/usr STRAW_TARGET=termux LANG=C LC_ALL=C
    unset XDG_CONFIG_HOME XDG_DATA_HOME XDG_CACHE_HOME
    cp -r "$REPO" "$HOME/.local/share/chezmoi"
    chezmoi init --promptDefaults --promptChoice "Idioma / Language (pt or en)=en" >/dev/null 2>&1
    chezmoi apply --exclude=scripts >/dev/null 2>&1
    # a lista que o menu apaga, tirada do próprio código (sem os binários, que o chezmoi não gera)
    PROGRAMA="$(sed -n '/^var programFiles/,/^}/s/^\t"\(.*\)",$/\1/p' "$REPO/internal/app/uninstall.go" | grep -v -e '/bin/straw$' -e 'straw-ui$'; echo .local/bin/straw)"
}

# o que o menu faz (internal/app/uninstall.go)
desinstalar() {
    mkdir -p "$HOME/.config/strawdotez"; : >"$HOME/.config/strawdotez/uninstalled"
    for f in $PROGRAMA; do rm -f "$HOME/$f"; done
}

@test "apply depois de desinstalar não traz nada do programa" {
    for f in $PROGRAMA; do [ -f "$HOME/$f" ]; done
    desinstalar
    chezmoi apply --force --exclude=scripts
    for f in $PROGRAMA; do [ ! -e "$HOME/$f" ] || { echo "voltou: $f"; return 1; }; done
    # sem perguntas sobre arquivos apagados
    chezmoi apply --no-tty --exclude=scripts </dev/null
    [ -f "$HOME/.bashrc" ]
}

@test "sem a marca o programa é instalado de novo" {
    desinstalar
    rm "$HOME/.config/strawdotez/uninstalled"
    chezmoi apply --force --exclude=scripts
    [ -f "$HOME/.local/bin/straw" ]
}

@test "o instalador tira a marca antes de aplicar" {
    mkdir -p "$T/stub" "$HOME/.config/strawdotez"; : >"$HOME/.config/strawdotez/uninstalled"
    printf '#!/bin/sh\n[ "$1" = apply ] && [ -e "$HOME/.config/strawdotez/uninstalled" ] && touch "$HOME/com-marca"\nexit 0\n' >"$T/stub/chezmoi"
    printf '#!/bin/sh\nexit 0\n' >"$T/stub/git"
    printf '#!/bin/sh\nexit 22\n' >"$T/stub/curl"
    chmod +x "$T/stub/"*
    PATH="$T/stub:$PATH" run bash "$REPO/install.sh" --defaults </dev/null
    echo "$output"
    [ "$status" -eq 0 ]
    [ ! -e "$HOME/.config/strawdotez/uninstalled" ]
    [ ! -e "$HOME/com-marca" ]
}
