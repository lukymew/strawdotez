#!/usr/bin/env bats
# Testes do `straw store` (addons) e do `straw scripts`. Usa os textos reais gerados pelo chezmoi.
# Sem o chezmoi no PATH os testes são pulados.

REPO="$BATS_TEST_DIRNAME/.."
STRAW="$REPO/dot_local/bin/executable_straw"

setup_file() {
    command -v chezmoi >/dev/null 2>&1 || skip "chezmoi não instalado"
    D="$BATS_FILE_TMPDIR"; mkdir -p "$D/data"
    printf '[data]\nlang="en"\nname="x"\nemail="a@b.c"\ndevice="cell"\nbanner=false\nhushlogin=true\n' > "$D/c.toml"
    for f in messages.sh fonts.tsv themes.tsv addons.tsv; do
        HOME="$D" PREFIX=/data/data/com.termux/files/usr \
            chezmoi execute-template --source "$REPO" --config "$D/c.toml" < "$REPO/dot_local/share/strawdotez/$f.tmpl" > "$D/data/$f"
    done
}

setup() {
    command -v chezmoi >/dev/null 2>&1 || skip "chezmoi não instalado"
    export STRAW_DIR="$BATS_FILE_TMPDIR/data" HOME="$BATS_TEST_TMPDIR" STRAW_ENV=termux STRAW_NO_APPLY=1
    export STRAW_CONFIG="$BATS_TEST_TMPDIR/chezmoi.toml" STRAW_SCRIPTS="$BATS_TEST_TMPDIR/Scripts"
    printf '[data]\n    lang = "en"\n    name = "x"\n    banner = true\n' > "$STRAW_CONFIG"
    unset PREFIX
    # o straw faz backup antes de mudar; para a lista, o chezmoi falso diz que há um .bashrc
    mkdir -p "$BATS_TEST_TMPDIR/stub"
    # o resto vai para o chezmoi de verdade, que gera o .bashrc em alguns testes
    printf '#!/bin/sh\n[ "$1" = managed ] && { echo .bashrc; exit 0; }\nexec %s "$@"\n' "$(command -v chezmoi)" > "$BATS_TEST_TMPDIR/stub/chezmoi"
    chmod +x "$BATS_TEST_TMPDIR/stub/chezmoi"
    export PATH="$BATS_TEST_TMPDIR/stub:$PATH"
    echo velho > "$HOME/.bashrc"
}

# ---- store

@test "store list: todos ligados no começo" {
    run bash "$STRAW" store list
    [ "$status" -eq 0 ]
    [[ "$output" == *$'utils\ton\t'* ]]
    [[ "$output" == *$'net\ton\t'* ]]
    [[ "$output" == *$'ai\ton\t'* ]]
}

@test "store off: grava addons_off e o list mostra desligado" {
    run bash "$STRAW" store off ai
    [ "$status" -eq 0 ]
    grep -q 'addons_off = "ai"' "$STRAW_CONFIG"
    run bash "$STRAW" store list
    [[ "$output" == *$'ai\toff\t'* ]]
    [[ "$output" == *$'net\ton\t'* ]]
}

@test "store off de dois e on de um: mantém só o que sobra" {
    bash "$STRAW" store off ai
    bash "$STRAW" store off net
    grep -q 'addons_off = "ai net"' "$STRAW_CONFIG"
    bash "$STRAW" store on ai
    grep -q 'addons_off = "net"' "$STRAW_CONFIG"
    bash "$STRAW" store on net
    grep -q 'addons_off = ""' "$STRAW_CONFIG"
}

@test "store: addon desconhecido e uso errado falham" {
    run bash "$STRAW" store off nada
    [ "$status" -eq 2 ]
    [[ "$output" == *"nada"* ]]
    run bash "$STRAW" store ligar
    [ "$status" -eq 2 ]
}

@test "store: o config renderizado deixa de ter as funções do addon desligado" {
    printf '[data]\nlang="pt"\nname="x"\nemail="a@b.c"\ndevice="cell"\nshell="bash"\nbanner=false\nhushlogin=true\naddons_off="ai net"\n' > "$BATS_TEST_TMPDIR/off.toml"
    PREFIX=/data/data/com.termux/files/usr chezmoi execute-template --source "$REPO" --config "$BATS_TEST_TMPDIR/off.toml" < "$REPO/dot_bashrc.tmpl" > "$BATS_TEST_TMPDIR/b.sh"
    bash -n "$BATS_TEST_TMPDIR/b.sh"
    ! grep -q '^llm()' "$BATS_TEST_TMPDIR/b.sh"
    ! grep -q 'ip-locator' "$BATS_TEST_TMPDIR/b.sh"
    grep -q 'function extract' "$BATS_TEST_TMPDIR/b.sh"
}

@test "store: sem addons_off no config (instalação antiga) tudo fica ligado" {
    PREFIX=/data/data/com.termux/files/usr chezmoi execute-template --source "$REPO" --config "$BATS_FILE_TMPDIR/c.toml" < "$REPO/dot_bashrc.tmpl" > "$BATS_TEST_TMPDIR/b.sh"
    grep -q '^llm()' "$BATS_TEST_TMPDIR/b.sh"
    grep -q 'function extract' "$BATS_TEST_TMPDIR/b.sh"
}

@test "config list não mostra a chave oculta addons_off" {
    run bash "$STRAW" config list
    [[ "$output" != *"addons_off"* ]]
}

# ---- store: meus addons e criar

@test "store new: cria o arquivo com cabeçalho, aparece em list e liga e desliga renomeando" {
    export STRAW_ADDONS="$BATS_TEST_TMPDIR/addons" EDITOR=true
    run bash "$STRAW" store new meu-addon
    [ "$status" -eq 0 ]
    [ -f "$STRAW_ADDONS/meu-addon.sh" ]
    run bash "$STRAW" store list
    [[ "$output" == *$'meu-addon\ton\t'* ]]
    run bash "$STRAW" store off meu-addon
    [ -f "$STRAW_ADDONS/meu-addon.sh.off" ] && [ ! -f "$STRAW_ADDONS/meu-addon.sh" ]
    run bash "$STRAW" store list
    [[ "$output" == *$'meu-addon\toff\t'* ]]
    run bash "$STRAW" store on meu-addon
    [ -f "$STRAW_ADDONS/meu-addon.sh" ]
}

@test "store new: nome inválido ou repetido (inclusive do catálogo) é recusado" {
    export STRAW_ADDONS="$BATS_TEST_TMPDIR/addons" EDITOR=true
    run bash "$STRAW" store new "Nome Ruim"
    [ "$status" -eq 2 ]
    run bash "$STRAW" store new ../x
    [ "$status" -eq 2 ]
    run bash "$STRAW" store new ai
    [ "$status" -eq 2 ]
    bash "$STRAW" store new ok1
    run bash "$STRAW" store new ok1
    [ "$status" -eq 2 ]
}

@test "addons seus são carregados pelo bash (e o desligado não)" {
    export STRAW_ADDONS="$BATS_TEST_TMPDIR/addons"; mkdir -p "$STRAW_ADDONS"
    echo 'export ADDON_A=sim' > "$STRAW_ADDONS/a.sh"
    echo 'export ADDON_B=sim' > "$STRAW_ADDONS/b.sh.off"
    chezmoi execute-template --source "$REPO" --config "$BATS_FILE_TMPDIR/c.toml" < "$REPO/.chezmoitemplates/addons_user" > "$BATS_TEST_TMPDIR/ld.sh"
    sed -i "s|\"\$HOME\"/.config/strawdotez/addons|$STRAW_ADDONS|" "$BATS_TEST_TMPDIR/ld.sh"
    run bash -c '. "$1"; echo "A=$ADDON_A B=$ADDON_B"' _ "$BATS_TEST_TMPDIR/ld.sh"
    [[ "$output" == *"A=sim B="* ]]
    [[ "$output" != *"B=sim"* ]]
}

@test "zsh: a pasta de addons vazia não dá erro de glob" {
    command -v zsh >/dev/null 2>&1 || skip "zsh não instalado"
    mkdir -p "$BATS_TEST_TMPDIR/ad"
    chezmoi execute-template --source "$REPO" --config "$BATS_FILE_TMPDIR/c.toml" < "$REPO/.chezmoitemplates/addons_user" > "$BATS_TEST_TMPDIR/ld.sh"
    sed -i "s|\"\$HOME\"/.config/strawdotez/addons|$BATS_TEST_TMPDIR/ad|" "$BATS_TEST_TMPDIR/ld.sh"
    run zsh -c '. "$1"; echo ok' _ "$BATS_TEST_TMPDIR/ld.sh"
    [ "$status" -eq 0 ]
    [[ "$output" == *ok* ]]
}

# ---- scripts

@test "scripts list: sem pastas não dá erro" {
    run bash "$STRAW" scripts list
    [ "$status" -eq 0 ]
}

@test "scripts list e run: roda executável, .sh e .py dos seus" {
    mkdir -p "$STRAW_SCRIPTS"
    printf '#!/bin/sh\necho oi-exec "$1"\n' > "$STRAW_SCRIPTS/a"; chmod +x "$STRAW_SCRIPTS/a"
    echo 'echo oi-sh' > "$STRAW_SCRIPTS/b.sh"
    run bash "$STRAW" scripts list
    [ "$status" -eq 0 ]
    [[ "$output" == *$'a\tmine'* ]] && [[ "$output" == *$'b.sh\tmine'* ]]
    run bash "$STRAW" scripts run a x
    [[ "$output" == *"oi-exec x"* ]]
    run bash "$STRAW" scripts run b.sh
    [[ "$output" == *"oi-sh"* ]]
}

@test "scripts: os do projeto aparecem como project e os seus têm prioridade" {
    export STRAW_PROJECT_SCRIPTS="$BATS_TEST_TMPDIR/proj"; mkdir -p "$STRAW_PROJECT_SCRIPTS" "$STRAW_SCRIPTS"
    echo 'echo do-projeto' > "$STRAW_PROJECT_SCRIPTS/dup.sh"
    echo 'echo do-projeto' > "$STRAW_PROJECT_SCRIPTS/so-proj.sh"
    echo 'echo meu' > "$STRAW_SCRIPTS/dup.sh"
    run bash "$STRAW" scripts list
    [[ "$output" == *$'so-proj.sh\tproject'* ]]
    run bash "$STRAW" scripts run dup.sh
    [[ "$output" == "meu" ]]
    run bash "$STRAW" scripts run so-proj.sh
    [[ "$output" == "do-projeto" ]]
}

@test "scripts new: cria executável com cabeçalho, .sh por padrão, e recusa repetido ou nome ruim" {
    export EDITOR=true
    run bash "$STRAW" scripts new faz-algo
    [ "$status" -eq 0 ]
    [ -x "$STRAW_SCRIPTS/faz-algo.sh" ]
    head -n 1 "$STRAW_SCRIPTS/faz-algo.sh" | grep -q '^#!/usr/bin/env bash'
    run bash "$STRAW" scripts new faz-algo
    [ "$status" -eq 2 ]
    run bash "$STRAW" scripts new "a b"
    [ "$status" -eq 2 ]
    run bash "$STRAW" scripts new ../x
    [ "$status" -eq 2 ]
}

@test "scripts: nome com barra, inexistente e sem como rodar são recusados" {
    mkdir -p "$STRAW_SCRIPTS"; echo x > "$STRAW_SCRIPTS/semext"
    run bash "$STRAW" scripts run ../etc/passwd
    [ "$status" -eq 2 ]
    run bash "$STRAW" scripts run nao-existe
    [ "$status" -eq 2 ]
    run bash "$STRAW" scripts run semext
    [ "$status" -eq 2 ]
}

@test "scripts do projeto: têm sintaxe válida e descrição nos dois idiomas" {
    for f in "$REPO"/dot_local/share/strawdotez/scripts/executable_*.sh; do
        bash -n "$f"
        grep -q '^# desc.pt: ' "$f"
        grep -q '^# desc.en: ' "$f"
    done
}
