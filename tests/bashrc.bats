#!/usr/bin/env bats
# O script que grava o $PREFIX/etc/bash.bashrc do Termux: cópia antes, e edição sua só com confirmação.

REPO="$BATS_TEST_DIRNAME/.."

setup() {
    command -v chezmoi >/dev/null 2>&1 || skip "chezmoi não instalado"
    T="$BATS_TEST_TMPDIR"; mkdir -p "$T/home" "$T/usr/etc" "$T/stub"
    export HOME="$T/home" LANG=C LC_ALL=C
    printf '[data]\nlang="en"\nname="x"\nemail="a@b.c"\ndevice="cell"\nbanner=false\nhushlogin=true\n' >"$T/c.toml"
    PREFIX=/data/data/com.termux/files/usr chezmoi execute-template --source "$REPO" --config "$T/c.toml" \
        <"$REPO/.chezmoiscripts/run_onchange_install-termux-bash-bashrc.sh.tmpl" >"$T/s.sh"
    export PREFIX="$T/usr"
    RC="$PREFIX/etc/bash.bashrc"
    # o "pacote bash" falso diz qual é o arquivo de fábrica
    echo "de fabrica" >"$RC"
    printf '#!/bin/sh\necho " %s %s"\n' "$RC" "$(md5sum "$RC" | cut -d' ' -f1)" >"$T/stub/dpkg-query"
    chmod +x "$T/stub/dpkg-query"
    export PATH="$T/stub:$PATH"
}

copias() { cat "$HOME"/straw-backup/copias/bash.bashrc.*; }
responde() { printf '%s\n' "$1" | script -qec "bash $T/s.sh" /dev/null; }

@test "bash.bashrc de fábrica: grava sem perguntar e guarda a cópia" {
    run bash "$T/s.sh"
    [ "$status" -eq 0 ]
    ! grep -qx "de fabrica" "$RC"
    [ "$(copias)" = "de fabrica" ]
    [ "$(cat "$RC.bkp")" = "de fabrica" ]
}

@test "bash.bashrc que nós gravamos: atualiza sem perguntar, com cópia" {
    bash "$T/s.sh"
    rm -rf "$HOME/straw-backup"
    sed -i 's/STRAW_BASHRC_EOF$/STRAW_BASHRC_EOF/; /^STRAW_BASHRC_EOF$/i # versao nova' "$T/s.sh"
    cp "$RC" "$T/antigo"
    run bash "$T/s.sh" </dev/null
    [ "$status" -eq 0 ]
    grep -qx "# versao nova" "$RC"
    cmp "$T/antigo" "$HOME"/straw-backup/copias/bash.bashrc.*
}

@test "bash.bashrc editado, sem terminal: fica como está e a versão nova vai para o lado" {
    echo "minha edicao" >"$RC"
    run bash "$T/s.sh" </dev/null
    echo "$output"
    [ "$status" -eq 0 ]
    [ "$(cat "$RC")" = "minha edicao" ]
    [ -s "$HOME/.local/share/strawdotez/bash.bashrc.novo" ]
    [[ "$output" == *"left as it is"* ]]
}

@test "bash.bashrc editado: pergunta; 'n' mantém e 's' grava depois da cópia" {
    command -v script >/dev/null 2>&1 || skip "script (util-linux) não instalado"
    echo "minha edicao" >"$RC"
    run responde n
    [ "$(cat "$RC")" = "minha edicao" ]
    [[ "$output" == *"Overwrite"* ]]
    run responde y
    echo "$output"
    [ "$status" -eq 0 ]
    ! grep -qx "minha edicao" "$RC"
    [ "$(copias)" = "minha edicao" ]
}
