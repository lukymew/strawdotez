#!/usr/bin/env bats
# Testes do `straw config` (ler e gravar opções). Usa os textos reais gerados pelo chezmoi.
# Sem o chezmoi no PATH os testes são pulados.

REPO="$BATS_TEST_DIRNAME/.."
STRAW="$REPO/dot_local/bin/executable_straw"

setup_file() {
    command -v chezmoi >/dev/null 2>&1 || skip "chezmoi não instalado"
    D="$BATS_FILE_TMPDIR"; mkdir -p "$D/data"
    printf '[data]\nlang="en"\nname="x"\nemail="a@b.c"\ndevice="cell"\nbanner=false\nhushlogin=true\n' > "$D/c.toml"
    mkdir -p "$D/data/logos" && cp "$REPO"/dot_local/share/strawdotez/logos/*.txt "$D/data/logos/"
    for f in messages.sh fonts.tsv themes.tsv; do
        HOME="$D" PREFIX=/data/data/com.termux/files/usr \
            chezmoi execute-template --source "$REPO" --config "$D/c.toml" < "$REPO/dot_local/share/strawdotez/$f.tmpl" > "$D/data/$f"
    done
}

setup() {
    command -v chezmoi >/dev/null 2>&1 || skip "chezmoi não instalado"
    export STRAW_DIR="$BATS_FILE_TMPDIR/data" HOME="$BATS_TEST_TMPDIR" STRAW_ENV=termux STRAW_NO_APPLY=1
    export STRAW_CONFIG="$BATS_TEST_TMPDIR/chezmoi.toml"
    # o backup pergunta ao chezmoi o que guardar; aqui só há um .bashrc
    mkdir -p "$BATS_TEST_TMPDIR/stub"
    printf '#!/bin/sh\n[ "$1" = managed ] && echo .bashrc\nexit 0\n' > "$BATS_TEST_TMPDIR/stub/chezmoi"
    chmod +x "$BATS_TEST_TMPDIR/stub/chezmoi"
    export PATH="$BATS_TEST_TMPDIR/stub:$PATH"
    echo velho > "$HOME/.bashrc"
    cat > "$STRAW_CONFIG" <<'T'
[data]
    lang = "en"
    name = "Ana"
    email = "ana@example.com"
    device = "cell"
    banner = true
    hushlogin = true
T
}

@test "list mostra os padrões de shell e fonte quando faltam" {
    run bash "$STRAW" config list
    [ "$status" -eq 0 ]
    [[ "$output" == *$'shell\tbash'* ]]
    [[ "$output" == *$'font\tdefault'* ]]
    [[ "$output" == *$'lang\ten'* ]]
}

@test "set troca o valor de uma chave que já existe" {
    run bash "$STRAW" config set lang pt
    [ "$status" -eq 0 ]
    grep -q '^    lang = "pt"$' "$STRAW_CONFIG"
    [ "$(grep -c 'lang' "$STRAW_CONFIG")" -eq 1 ]
}

@test "set cria a chave que falta dentro de [data]" {
    run bash "$STRAW" config set shell zsh
    [ "$status" -eq 0 ]
    [ "$(sed -n 1p "$STRAW_CONFIG")" = "[data]" ]
    grep -q '^    shell = "zsh"$' "$STRAW_CONFIG"
    run bash "$STRAW" config get shell
    [ "$output" = "zsh" ]
}

@test "set aceita só fontes que existem em fonts.tsv" {
    run bash "$STRAW" config set font jetbrains
    [ "$status" -eq 0 ]
    run bash "$STRAW" config set font comic-sans
    [ "$status" -eq 2 ]
    run bash "$STRAW" config get font
    [ "$output" = "jetbrains" ]
}

@test "valor inválido é recusado e o arquivo não muda" {
    cp "$STRAW_CONFIG" "$BATS_TEST_TMPDIR/antes"
    run bash "$STRAW" config set shell fish
    [ "$status" -eq 2 ]
    run bash "$STRAW" config set device phablet
    [ "$status" -eq 2 ]
    cmp "$STRAW_CONFIG" "$BATS_TEST_TMPDIR/antes"
}

@test "chave desconhecida é recusada" {
    run bash "$STRAW" config set senha 123
    [ "$status" -eq 2 ]
    run bash "$STRAW" config get senha
    [ "$status" -eq 2 ]
}

@test "booleanos ficam sem aspas" {
    run bash "$STRAW" config set banner false
    [ "$status" -eq 0 ]
    grep -q '^    banner = false$' "$STRAW_CONFIG"
}

@test "nome com caracteres especiais é gravado como texto" {
    run bash "$STRAW" config set name 'Ana & Cia / 100%'
    [ "$status" -eq 0 ]
    run bash "$STRAW" config get name
    [ "$output" = 'Ana & Cia / 100%' ]
}

@test "aspas e barra invertida no nome são recusadas" {
    run bash "$STRAW" config set name 'a"b'
    [ "$status" -eq 2 ]
    run bash "$STRAW" config set name 'a\b'
    [ "$status" -eq 2 ]
    run bash "$STRAW" config get name
    [ "$output" = "Ana" ]
}

@test "sem o arquivo de configuração avisa e sai com 1" {
    rm "$STRAW_CONFIG"
    run bash "$STRAW" config set lang pt
    [ "$status" -eq 1 ]
}

@test "config sem terminal lista as opções" {
    run bash "$STRAW" config </dev/null
    [ "$status" -eq 0 ]
    [[ "$output" == *$'device\tcell'* ]]
}

@test "tema: só aceita os que existem em themes.tsv" {
    run bash "$STRAW" config set theme dracula
    [ "$status" -eq 0 ]
    run bash "$STRAW" config set theme neon
    [ "$status" -eq 2 ]
    run bash "$STRAW" config get theme
    [ "$output" = "dracula" ]
}

@test "prompt starship instala o pacote quando falta" {
    # PATH só com o necessário (sem starship de verdade) e um pkg falso
    mkdir -p "$BATS_TEST_TMPDIR/bin"
    for c in bash awk sed grep cat cut head id tr chezmoi mkdir mktemp rm mv chmod find sort tar gzip sha256sum date wc printf; do
        p="$(command -v "$c")" && ln -sf "$p" "$BATS_TEST_TMPDIR/bin/$c"
    done
    printf '#!/bin/sh\necho "$@" >> "$BATS_TEST_TMPDIR/pkg.log"\n' > "$BATS_TEST_TMPDIR/bin/pkg"
    chmod +x "$BATS_TEST_TMPDIR/bin/pkg"
    PATH="$BATS_TEST_TMPDIR/bin" run bash "$STRAW" config set prompt starship
    [ "$status" -eq 0 ]
    grep -q 'install -y starship' "$BATS_TEST_TMPDIR/pkg.log"
    run bash "$STRAW" config get prompt
    [ "$output" = "starship" ]
}

@test "prompt default não instala nada" {
    run bash "$STRAW" config set prompt default
    [ "$status" -eq 0 ]
    run bash "$STRAW" config set prompt zsh
    [ "$status" -eq 2 ]
}

@test "trocar o tema apaga o colors.properties antes do apply (evita a pergunta do chezmoi)" {
    unset STRAW_NO_APPLY
    mkdir -p "$HOME/.termux" "$BATS_TEST_TMPDIR/bin"
    echo velho > "$HOME/.termux/colors.properties"
    echo velho > "$HOME/.bashrc"
    printf '#!/bin/sh\n[ "$1" = managed ] && { echo .bashrc; exit 0; }\nif [ -e "$HOME/.termux/colors.properties" ]; then echo ainda-existe > "$HOME/visto"; else echo apagado > "$HOME/visto"; fi\n' > "$BATS_TEST_TMPDIR/bin/chezmoi"
    chmod +x "$BATS_TEST_TMPDIR/bin/chezmoi"
    PATH="$BATS_TEST_TMPDIR/bin:$PATH" run bash "$STRAW" config set theme default
    [ "$status" -eq 0 ]
    [ "$(cat "$HOME/visto")" = "apagado" ]
}

@test "o help lista o comando config" {
    run bash "$STRAW" help
    [[ "$output" == *"straw config"* ]]
}

@test "logo: o padrão é obscure e a lista traz os prontos mais custom e none" {
    run bash "$STRAW" config get logo
    [ "$output" = "obscure" ]
    run bash -c "source <(sed '/^case \"\${1:-}\"/,\$d' '$STRAW'); cfg_opts logo"
    [[ "$output" == *"straw"* && "$output" == *"minimal"* && "$output" == *"custom"* && "$output" == *"none"* ]]
}

@test "logo: set grava um logo pronto e recusa um que não existe" {
    run bash "$STRAW" config set logo straw
    [ "$status" -eq 0 ]
    [ "$(bash "$STRAW" config get logo)" = "straw" ]
    run bash "$STRAW" config set logo inexistente
    [ "$status" -ne 0 ]
}

@test "logo: custom cria ~/.config/strawdotez/logo.txt para você editar" {
    run bash "$STRAW" config set logo custom
    [ "$status" -eq 0 ]
    [ -s "$HOME/.config/strawdotez/logo.txt" ]
}

copias() { ls "$HOME/.local/share/strawdotez/backups" 2>/dev/null | grep -c '\.tar\.gz$' || true; }
ultima() { ls "$HOME"/.local/share/strawdotez/backups/*.tar.gz | tail -n 1; }

@test "backup antes de mudar: guarda o valor antigo, os Scripts e o local.sh" {
    mkdir -p "$HOME/Scripts" "$HOME/.config/strawdotez" "$HOME/.config/chezmoi"
    echo 'echo oi' > "$HOME/Scripts/meu script.sh"
    echo 'alias a=b' > "$HOME/.config/strawdotez/local.sh"
    cp "$STRAW_CONFIG" "$HOME/.config/chezmoi/chezmoi.toml"
    export STRAW_CONFIG="$HOME/.config/chezmoi/chezmoi.toml"
    run bash "$STRAW" config set lang pt
    [ "$status" -eq 0 ]
    [ "$(copias)" -eq 1 ]
    mkdir "$BATS_TEST_TMPDIR/x"; tar -C "$BATS_TEST_TMPDIR/x" -xzf "$(ultima)"
    grep -q 'lang = "en"' "$BATS_TEST_TMPDIR/x/.config/chezmoi/chezmoi.toml"
    [ -f "$BATS_TEST_TMPDIR/x/.bashrc" ]
    [ -f "$BATS_TEST_TMPDIR/x/Scripts/meu script.sh" ]
    [ -f "$BATS_TEST_TMPDIR/x/.config/strawdotez/local.sh" ]
}

@test "backup: valor inválido não cria cópia" {
    run bash "$STRAW" config set shell fish
    [ "$status" -eq 2 ]
    [ "$(copias)" -eq 0 ]
}

@test "backup: se não der para copiar, a opção não muda" {
    printf '#!/bin/sh\nexit 1\n' > "$BATS_TEST_TMPDIR/stub/chezmoi"
    cp "$STRAW_CONFIG" "$BATS_TEST_TMPDIR/antes"
    run bash "$STRAW" config set lang pt
    [ "$status" -eq 1 ]
    cmp "$STRAW_CONFIG" "$BATS_TEST_TMPDIR/antes"
}

@test "backup: ficam só as 10 cópias mais novas" {
    for i in $(seq 1 13); do
        echo "$i" > "$HOME/.bashrc"
        bash "$STRAW" config set lang pt >/dev/null
    done
    [ "$(copias)" -eq 10 ]
    mkdir "$BATS_TEST_TMPDIR/x"; tar -C "$BATS_TEST_TMPDIR/x" -xzf "$(ultima)"
    [ "$(cat "$BATS_TEST_TMPDIR/x/.bashrc")" = 13 ]
}
