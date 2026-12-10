#!/usr/bin/env bats
# Testes do download do straw-ui no install.sh (função get_ui), sem rede:
# a "release" é uma pasta local servida por file://.

INSTALL="$BATS_TEST_DIRNAME/../install.sh"

setup() {
    T="$BATS_TEST_TMPDIR"
    export HOME="$T/home" TMPDIR="$T/tmp"
    mkdir -p "$HOME" "$TMPDIR" "$T/rel"
    case "$(uname -m)" in
        aarch64|arm64) A=arm64 ;;
        x86_64|amd64)  A=amd64 ;;
        *) skip "arquitetura sem binário" ;;
    esac
    printf '#!/bin/sh\necho ui\n' > "$T/rel/straw-ui-linux-$A"
    export STRAW_UI_URL="file://$T/rel"
    REPO=x; ver=""
}

# carrega só a função get_ui do install.sh
load_ui() { eval "$(sed -n '/^get_ui() {/,/^}/p' "$INSTALL")"; }

@test "com checksum correto instala o binário executável" {
    (cd "$T/rel" && sha256sum "straw-ui-linux-$A" > SHA256SUMS)
    load_ui
    run get_ui
    [ "$status" -eq 0 ]
    [ -x "$HOME/.local/bin/straw-ui" ]
}

@test "com checksum errado recusa e não instala nada" {
    echo "0000000000000000000000000000000000000000000000000000000000000000  straw-ui-linux-$A" > "$T/rel/SHA256SUMS"
    load_ui
    run get_ui
    [ "$status" -eq 1 ]
    [ ! -e "$HOME/.local/bin/straw-ui" ]
}

@test "sem o binário na release retorna erro e não instala nada" {
    rm "$T/rel/straw-ui-linux-$A"
    echo "abc  straw-ui-linux-$A" > "$T/rel/SHA256SUMS"
    load_ui
    run get_ui
    [ "$status" -eq 1 ]
    [ ! -e "$HOME/.local/bin/straw-ui" ]
}

@test "sem SHA256SUMS na release retorna erro" {
    load_ui
    run get_ui
    [ "$status" -eq 1 ]
    [ ! -e "$HOME/.local/bin/straw-ui" ]
}

@test "falha no download não deixa pasta temporária" {
    rm "$T/rel/straw-ui-linux-$A"
    load_ui
    run get_ui
    [ "$status" -eq 1 ]
    [ -z "$(ls -A "$TMPDIR")" ]
}

# ---- binário straw (Go): opcional, vai para ~/.local/share/strawdotez/bin/straw
load_straw() { eval "$(sed -n '/^get_straw() {/,/^}/p' "$INSTALL")"; }

@test "straw: com checksum correto instala em share/strawdotez/bin" {
    printf '#!/bin/sh\necho go\n' > "$T/rel/straw-linux-$A"
    (cd "$T/rel" && sha256sum "straw-linux-$A" > SHA256SUMS)
    load_straw
    run get_straw
    [ "$status" -eq 0 ]
    [ -x "$HOME/.local/share/strawdotez/bin/straw" ]
    [ "$("$HOME/.local/share/strawdotez/bin/straw")" = "go" ]
}

@test "straw: checksum errado recusa (1) e não instala" {
    printf '#!/bin/sh\necho go\n' > "$T/rel/straw-linux-$A"
    echo "0000000000000000000000000000000000000000000000000000000000000000  straw-linux-$A" > "$T/rel/SHA256SUMS"
    load_straw
    run get_straw
    [ "$status" -eq 1 ]
    [ ! -e "$HOME/.local/share/strawdotez/bin/straw" ]
}

@test "straw: release sem o binário devolve 2 (silencioso)" {
    (cd "$T/rel" && sha256sum "straw-ui-linux-$A" > SHA256SUMS)
    load_straw
    run get_straw
    [ "$status" -eq 2 ]
    [ -z "$output" ]
    [ ! -e "$HOME/.local/share/strawdotez/bin/straw" ]
}

@test "straw: sem SHA256SUMS devolve 1" {
    load_straw
    run get_straw
    [ "$status" -eq 1 ]
}

@test "straw: não deixa lixo na pasta temporária" {
    printf '#!/bin/sh\necho go\n' > "$T/rel/straw-linux-$A"
    (cd "$T/rel" && sha256sum "straw-linux-$A" > SHA256SUMS)
    load_straw
    run get_straw
    [ -z "$(ls -A "$TMPDIR")" ]
}

@test "instalador: a mensagem final traz os próximos passos em pt e en" {
    grep -q 'Próximos passos' install.sh
    grep -q 'Next steps' install.sh
    grep -q "straw doctor' confere" install.sh
}
