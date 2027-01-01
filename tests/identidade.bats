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
