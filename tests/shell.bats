#!/usr/bin/env bats
# Troca do shell padrão no Linux: sem root, o instalador não pode parar esperando senha.

REPO="$BATS_TEST_DIRNAME/.."

setup() {
    command -v chezmoi >/dev/null 2>&1 || skip "chezmoi não instalado"
    T="$BATS_TEST_TMPDIR"; mkdir -p "$T/home" "$T/stub"
    export HOME="$T/home" LANG=C LC_ALL=C
    printf '[data]\nlang="en"\nname="x"\nemail="a@b.c"\ndevice="cell"\ntarget="debian"\nshell="zsh"\n' >"$T/c.toml"
    chezmoi execute-template --source "$REPO" --config "$T/c.toml" \
        <"$REPO/.chezmoiscripts/run_onchange_after_set-default-shell.sh.tmpl" >"$T/s.sh"
    # um chsh que ficaria esperando a senha para sempre, se fosse chamado sem root
    printf '#!/bin/sh\necho "$@" >>"%s/chsh.log"\n[ -e "%s/root" ] || sleep 60\n' "$T" "$T" >"$T/stub/chsh"
    printf '#!/bin/sh\n[ "$1" = -un ] && { echo eu; exit; }\n[ -e "%s/root" ] && echo 0 || echo 1000\n' "$T" >"$T/stub/id"
    printf '#!/bin/sh\necho "eu:x:1000:1000::/home/eu:/bin/bash"\n' >"$T/stub/getent"
    printf '#!/bin/sh\nexit 1\n' >"$T/stub/sudo"   # sudo -n sem senha guardada
    printf '#!/bin/sh\nexit 0\n' >"$T/stub/zsh"
    chmod +x "$T/stub/"*
    export PATH="$T/stub:$PATH"
}

@test "shell: sem root não chama o chsh que pede senha e mostra o comando" {
    run timeout 10 bash "$T/s.sh"
    echo "$output"
    [ "$status" -eq 0 ]
    [[ "$output" == *"chsh -s $T/stub/zsh"* ]]
    [ ! -e "$T/chsh.log" ]
}

@test "shell: como root troca sem perguntar nada" {
    : >"$T/root"
    run timeout 10 bash "$T/s.sh"
    [ "$status" -eq 0 ]
    grep -qx -- "-s $T/stub/zsh eu" "$T/chsh.log"
}

@test "shell: se já é o shell atual, não faz nada" {
    printf '#!/bin/sh\necho "eu:x:1000:1000::/home/eu:/usr/bin/zsh"\n' >"$T/stub/getent"
    run timeout 10 bash "$T/s.sh"
    [ "$status" -eq 0 ]
    [ -z "$output" ]
    [ ! -e "$T/chsh.log" ]
}
