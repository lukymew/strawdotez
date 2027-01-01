#!/usr/bin/env bats
# Trocar tema ou fonte sem internet não pode apagar o que estava. Usa o chezmoi de verdade, com o
# alvo Termux numa HOME temporária, sem rodar os scripts (eles só funcionam no Termux).
# Precisa de chezmoi, git e internet na primeira aplicação.

REPO="$BATS_TEST_DIRNAME/.."
STRAW="$REPO/dot_local/bin/executable_straw"

setup() {
    command -v chezmoi >/dev/null 2>&1 || skip "chezmoi não instalado"
    T="$BATS_TEST_TMPDIR"
    CZ="$(command -v chezmoi)"
    mkdir -p "$T/home/.local/share" "$T/stub"
    export HOME="$T/home" PREFIX=/data/data/com.termux/files/usr STRAW_TARGET=termux STRAW_ENV=termux LANG=C LC_ALL=C
    unset XDG_CONFIG_HOME XDG_DATA_HOME XDG_CACHE_HOME STRAW_DIR STRAW_CONFIG STRAW_NO_APPLY STRAW_QUIET
    cp -r "$REPO" "$HOME/.local/share/chezmoi"
    printf '#!/bin/sh\n[ "$1" = apply ] && exec %s "$@" --exclude=scripts\nexec %s "$@"\n' "$CZ" "$CZ" >"$T/stub/chezmoi"
    chmod +x "$T/stub/chezmoi"
    export PATH="$T/stub:$PATH"
    chezmoi init --promptDefaults --promptChoice "Idioma / Language (pt or en)=en" >/dev/null 2>&1
    chezmoi apply >/dev/null 2>&1
    CFG="$HOME/.config/chezmoi/chezmoi.toml"
    COR="$HOME/.termux/colors.properties"
    FONTE="$HOME/.termux/font.ttf"
    cp "$CFG" "$T/cfg"; cp "$COR" "$T/cor"; cp "$FONTE" "$T/fonte"
}

sem_rede() { export https_proxy=http://127.0.0.1:1 HTTPS_PROXY=http://127.0.0.1:1 NO_PROXY= no_proxy=; }

tudo_igual() {
    cmp "$T/cfg" "$CFG"
    cmp "$T/cor" "$COR"
    cmp "$T/fonte" "$FONTE"
    [ ! -e "$CFG.antes" ] && [ ! -e "$COR.antes" ] && [ ! -e "$FONTE.antes" ]
    chezmoi apply --no-tty   # o apply seguinte não fica quebrado
}

@test "sem internet: trocar o tema não muda nada" {
    sem_rede
    run bash "$STRAW" config set theme nord
    echo "$output"
    [ "$status" -ne 0 ]
    [[ "$output" == *"Nothing changed"* ]]
    [[ "$output" != *"Saved:"* ]]
    tudo_igual
}

@test "sem internet: trocar a fonte não muda nada" {
    sem_rede
    run bash "$STRAW" config set font hack
    echo "$output"
    [ "$status" -ne 0 ]
    tudo_igual
}

@test "com internet: a troca vale e não sobra cópia" {
    run bash "$STRAW" config set theme nord
    echo "$output"
    [ "$status" -eq 0 ]
    grep -q 'theme = "nord"' "$CFG"
    [[ "$output" == *"Saved: theme=nord"* ]]
    [ ! -e "$CFG.antes" ] && [ ! -e "$COR.antes" ]
}

@test "Ctrl+C no meio da troca devolve o tema" {
    printf '#!/bin/sh\n[ "$1" = apply ] && [ "$2" != --no-tty ] && { kill -INT 0; sleep 2; exit 130; }\nexec %s "$@" --exclude=scripts\n' "$CZ" >"$T/stub/chezmoi"
    run setsid --wait bash "$STRAW" config set theme nord
    echo "$output"
    [ "$status" -ne 0 ]
    cmp "$T/cfg" "$CFG"
    cmp "$T/cor" "$COR"
    [ ! -e "$COR.antes" ]
}
