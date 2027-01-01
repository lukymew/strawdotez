#!/usr/bin/env bats
# Nome e e-mail do git: o que a pessoa digitou é o que o git lê. Usa chezmoi e git de verdade numa
# HOME temporária.

REPO="$BATS_TEST_DIRNAME/.."
STRAW="$REPO/dot_local/bin/executable_straw"

setup() {
    command -v chezmoi >/dev/null 2>&1 || skip "chezmoi não instalado"
    export HOME="$BATS_TEST_TMPDIR" PREFIX=/data/data/com.termux/files/usr STRAW_ENV=termux LANG=C LC_ALL=C
    unset XDG_CONFIG_HOME GIT_CONFIG_GLOBAL
}

# modelo NOME EMAIL -> gera o ~/.gitconfig-local como o chezmoi faz na instalação
modelo() {
    mkdir -p "$BATS_TEST_TMPDIR/src"
    printf '[data]\nname=%s\nemail=%s\n' "$1" "$2" >"$BATS_TEST_TMPDIR/c.toml"
    chezmoi execute-template --source "$BATS_TEST_TMPDIR/src" --config "$BATS_TEST_TMPDIR/c.toml" \
        <"$REPO/create_private_dot_gitconfig-local.tmpl" >"$HOME/.gitconfig-local"
}

@test "nome com # e ; chega inteiro ao git" {
    modelo "'Ana #1; João'" "'a#b@x.test'"
    [ "$(git config -f "$HOME/.gitconfig-local" user.name)" = 'Ana #1; João' ]
    [ "$(git config -f "$HOME/.gitconfig-local" user.email)" = 'a#b@x.test' ]
}

@test "aspas e barra invertida no nome não quebram o arquivo" {
    modelo "'Ana \"A\" \\ B'" "''"
    [ "$(git config -f "$HOME/.gitconfig-local" user.name)" = 'Ana "A" \ B' ]
}

# configura com o straw e um chezmoi falso: o que importa aqui é o git
preparar() {
    mkdir -p "$BATS_TEST_TMPDIR/stub" "$BATS_TEST_TMPDIR/data" "$HOME/.config/chezmoi"
    printf '#!/bin/sh\n[ "$1" = managed ] && echo .gitconfig-local\nexit 0\n' >"$BATS_TEST_TMPDIR/stub/chezmoi"
    chmod +x "$BATS_TEST_TMPDIR/stub/chezmoi"
    export PATH="$BATS_TEST_TMPDIR/stub:$PATH" STRAW_DIR="$BATS_TEST_TMPDIR/data"
    printf 'M_cfg_saved="Saved: %%s"\nM_cfg_git_other="still %%s"\nM_cfg_applying=a\nM_cfg_restart=r\n' >"$STRAW_DIR/messages.sh"
    printf '[data]\n    name = "Ana"\n' >"$HOME/.config/chezmoi/chezmoi.toml"
    printf '[include]\n    path = ~/.gitconfig-local\n' >"$HOME/.gitconfig"
    printf '# meu comentário\n[user]\n    name = "Ana"\n[alias]\n    st = status\n' >"$HOME/.gitconfig-local"
}
efetivo() { (cd "$HOME" && git config --global --includes --get "user.$1"); }

@test "config set name e email mudam o que o git usa e guardam o resto do arquivo" {
    preparar
    run bash "$STRAW" config set name 'Bia #2'
    echo "$output"
    [ "$status" -eq 0 ]
    [ "$(efetivo name)" = 'Bia #2' ]
    bash "$STRAW" config set email 'bia@x.test'
    [ "$(efetivo email)" = 'bia@x.test' ]
    [ "$(efetivo name)" = 'Bia #2' ]
    grep -q 'meu comentário' "$HOME/.gitconfig-local"
    [ "$(git config -f "$HOME/.gitconfig-local" alias.st)" = status ]
    # a cópia de antes tem o nome antigo
    mkdir "$BATS_TEST_TMPDIR/x"
    tar -C "$BATS_TEST_TMPDIR/x" -xzf "$(ls "$HOME"/.local/share/strawdotez/backups/*.tar.gz | head -n 1)"
    grep -q '"Ana"' "$BATS_TEST_TMPDIR/x/.gitconfig-local"
}

@test "nome vazio tira o nome do git" {
    preparar
    bash "$STRAW" config set name ''
    run efetivo name
    [ -z "$output" ]
}

@test "se outro arquivo vale mais, avisa" {
    preparar
    printf '[user]\n    name = Outro\n' >>"$HOME/.gitconfig"
    run bash "$STRAW" config set name Bia
    [[ "$output" == *"still Outro"* ]]
}
