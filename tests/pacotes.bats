#!/usr/bin/env bats
# Falha de pacote não pode passar como sucesso: script do chezmoi, `straw install` e install.sh.
# Gerenciadores de pacote falsos. Precisa de chezmoi (o teste do instalador, também de internet).

REPO="$BATS_TEST_DIRNAME/.."
STRAW="$REPO/dot_local/bin/executable_straw"
SCRIPT="$REPO/.chezmoiscripts/run_onchange_before_install-termux-packages.sh.tmpl"

setup() {
    command -v chezmoi >/dev/null 2>&1 || skip "chezmoi não instalado"
    T="$BATS_TEST_TMPDIR"; mkdir -p "$T/home" "$T/stub" "$T/data"
    export HOME="$T/home" LANG=C LC_ALL=C
    unset XDG_CONFIG_HOME XDG_DATA_HOME XDG_CACHE_HOME
    # nada instalado e nada instala, enquanto não existir $T/rede
    printf '#!/bin/sh\n[ -e "%s/rede" ] && echo "install ok installed"\n' "$T" >"$T/stub/dpkg-query"
    for c in pkg apt-get sudo; do printf '#!/bin/sh\n[ -e "%s/rede" ]\n' "$T" >"$T/stub/$c"; done
    printf '#!/bin/sh\n[ -e "%s/rede" ]\n' "$T" >"$T/stub/apk"
    printf '#!/bin/sh\nexit 0\n' >"$T/stub/chsh"
    printf '#!/bin/sh\nexit 1\n' >"$T/stub/curl"
    chmod +x "$T/stub/"*
    export PATH="$T/stub:$PATH"
    PEND="$HOME/.cache/strawdotez/pkg-failed"
}

# gera o script de pacotes para um alvo, como o chezmoi faria agora
gera() {
    printf '[data]\nlang="en"\nname="x"\nemail="a@b.c"\ndevice="cell"\ntarget="%s"\n' "$1" >"$T/c.toml"
    PREFIX=/data/data/com.termux/files/usr \
        chezmoi execute-template --source "$REPO" --config "$T/c.toml" <"$SCRIPT"
}

@test "pacotes: a falha é anotada, o script muda para rodar de novo e o sucesso limpa" {
    for alvo in termux debian alpine; do
        rm -rf "$PEND" "$T/rede"
        gera "$alvo" >"$T/limpo.sh"
        run bash "$T/limpo.sh"
        echo "$output"
        [ "$status" -eq 0 ]   # o apply não para
        [[ "$output" == *"failed to install"* ]]
        [ "$(wc -l <"$PEND")" -ge 2 ]
        gera "$alvo" >"$T/de-novo.sh"
        ! cmp -s "$T/limpo.sh" "$T/de-novo.sh"
        : >"$T/rede"
        run bash "$T/de-novo.sh"
        [ "$status" -eq 0 ]
        [ ! -e "$PEND" ]
        cmp -s "$T/limpo.sh" <(gera "$alvo")
    done
}

@test "pacotes: straw install e straw profiles install saem com erro" {
    gera_msg() { chezmoi execute-template --source "$REPO" --config "$T/c.toml" <"$REPO/dot_local/share/strawdotez/messages.sh.tmpl"; }
    gera termux >/dev/null; gera_msg >"$T/data/messages.sh"
    export STRAW_DIR="$T/data" STRAW_ENV=termux STRAW_PROFILES="$T/perfis"
    mkdir -p "$STRAW_PROFILES"; echo algum >"$STRAW_PROFILES/meu.txt"
    run bash "$STRAW" install algum
    echo "$output"
    [ "$status" -ne 0 ]
    run bash "$STRAW" profiles install meu
    [ "$status" -ne 0 ]
    : >"$T/rede"
    run bash "$STRAW" install algum
    [ "$status" -eq 0 ]
}

@test "pacotes: o instalador não diz 'pronto' e sai com erro" {
    export STRAW_TARGET=debian STRAW_SRC="$REPO"
    run setsid --wait bash "$REPO/install.sh" --defaults </dev/null
    echo "$output"
    [ "$status" -eq 1 ]
    [[ "$output" == *"did NOT install"* ]]
    [[ "$output" != *"strawdotez: done!"* ]]
}
