#!/usr/bin/env bats
# Testes dos perfis seus (`straw profiles`). Usa os textos reais gerados pelo chezmoi.
# Sem o chezmoi no PATH os testes são pulados.

REPO="$BATS_TEST_DIRNAME/.."
STRAW="$REPO/dot_local/bin/executable_straw"

setup_file() {
    command -v chezmoi >/dev/null 2>&1 || skip "chezmoi não instalado"
    D="$BATS_FILE_TMPDIR"; mkdir -p "$D/data"
    printf '[data]\nlang="en"\nname="x"\nemail="a@b.c"\ndevice="cell"\nbanner=false\nhushlogin=true\n' > "$D/c.toml"
    for f in messages.sh fonts.tsv themes.tsv addons.tsv modules.tsv profiles.tsv; do
        HOME="$D" PREFIX=/data/data/com.termux/files/usr \
            chezmoi execute-template --source "$REPO" --config "$D/c.toml" < "$REPO/dot_local/share/strawdotez/$f.tmpl" > "$D/data/$f"
    done
}

setup() {
    command -v chezmoi >/dev/null 2>&1 || skip "chezmoi não instalado"
    T="$BATS_TEST_TMPDIR"; mkdir -p "$T/bin" "$T/home"
    export STRAW_DIR="$BATS_FILE_TMPDIR/data" HOME="$T/home" STRAW_ENV=termux STRAW_NO_APPLY=1
    export STRAW_CONFIG="$T/chezmoi.toml" STRAW_PROFILES="$T/profiles" EDITOR=true
    printf '[data]\n    lang = "en"\n' > "$STRAW_CONFIG"
    unset PREFIX
    # pkg de mentira: instala "tudo" e anota
    export CALLS="$T/calls"; : > "$CALLS"
    cat > "$T/bin/pkg" <<'STUB'
#!/bin/sh
echo "pkg $*" >> "$CALLS"
STUB
    cat > "$T/bin/dpkg-query" <<'STUB'
#!/bin/sh
exit 1
STUB
    chmod +x "$T/bin/pkg" "$T/bin/dpkg-query"
    export PATH="$T/bin:$PATH"
}

@test "profiles new: cria o arquivo com cabeçalho e aparece em list como mine" {
    run bash "$STRAW" profiles new meu
    [ "$status" -eq 0 ]
    [ -f "$STRAW_PROFILES/meu.txt" ]
    grep -q '^# ' "$STRAW_PROFILES/meu.txt"
    run bash "$STRAW" profiles list
    [[ "$output" == *$'meu\tmine'* ]]
    [[ "$output" == *$'minimal\tproject'* ]]
}

@test "profiles new: nome inválido ou repetido é recusado" {
    run bash "$STRAW" profiles new "Nome Ruim"
    [ "$status" -eq 2 ]
    run bash "$STRAW" profiles new ../x
    [ "$status" -eq 2 ]
    bash "$STRAW" profiles new ok
    run bash "$STRAW" profiles new ok
    [ "$status" -eq 2 ]
}

@test "profiles install: instala os pacotes do arquivo e resolve @modulo" {
    mkdir -p "$STRAW_PROFILES"
    printf '# meu kit\nhtop   # monitor\n@utils\n' > "$STRAW_PROFILES/kit.txt"
    run bash "$STRAW" profiles install kit
    [ "$status" -eq 0 ]
    grep -q 'htop' "$CALLS"
    grep -q 'jq' "$CALLS"
    ! grep -q '#' "$CALLS"
}

@test "profiles install: perfil vazio não instala nada e inexistente falha" {
    mkdir -p "$STRAW_PROFILES"; printf '# só comentário\n' > "$STRAW_PROFILES/vazio.txt"
    run bash "$STRAW" profiles install vazio
    [ "$status" -eq 0 ]
    [ ! -s "$CALLS" ]
    run bash "$STRAW" profiles install nao-existe
    [ "$status" -eq 2 ]
}

@test "profiles edit: abre o editor no arquivo do perfil" {
    mkdir -p "$STRAW_PROFILES"; echo htop > "$STRAW_PROFILES/e.txt"
    printf '#!/bin/sh\necho "$1" > "%s/ed"\n' "$T" > "$T/bin/meued"; chmod +x "$T/bin/meued"
    EDITOR=meued run bash "$STRAW" profiles edit e
    [ "$status" -eq 0 ]
    [ "$(cat "$T/ed")" = "$STRAW_PROFILES/e.txt" ]
}

@test "profiles: uso errado falha" {
    run bash "$STRAW" profiles ligar
    [ "$status" -eq 2 ]
    run bash "$STRAW" profiles install
    [ "$status" -eq 2 ]
}
