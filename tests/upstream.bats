#!/usr/bin/env bats
# `straw update` para quem guarda os dotfiles no próprio repositório: traz o projeto
# (upstream) sem perder o que é da pessoa.

STRAW="$BATS_TEST_DIRNAME/../dot_local/bin/executable_straw"

setup() {
    export HOME="$BATS_TEST_TMPDIR/home" STRAW_PINNED=1 LC_ALL=C
    export GIT_CONFIG_GLOBAL="$BATS_TEST_TMPDIR/gitconfig" GIT_CONFIG_SYSTEM=/dev/null
    mkdir -p "$HOME/.local/share/strawdotez" "$BATS_TEST_TMPDIR/bin"
    cat >"$HOME/.local/share/strawdotez/messages.sh" <<'M'
M_update_upstream_fail="upstream fail"
M_update_upstream_conflict="upstream conflict"
M_update_bin_pinned="pinned"
M
    cd "$BATS_TEST_TMPDIR" || return 1
    git config -f gitconfig init.defaultBranch main
    git config -f gitconfig user.name t
    git config -f gitconfig user.email t@t
    git init -q project && echo um >project/a && git -C project add a && git -C project commit -qm um
    git clone -q --bare project mine.git
    git clone -q mine.git src
    git -C src remote add upstream "$BATS_TEST_TMPDIR/project"
    printf '#!/bin/sh\n[ "$1" = source-path ] && echo "%s"\nexit 0\n' "$BATS_TEST_TMPDIR/src" >bin/chezmoi
    chmod +x bin/chezmoi
    export PATH="$BATS_TEST_TMPDIR/bin:$PATH"
}

novidade() { # arquivo conteúdo
    echo "$2" >"$BATS_TEST_TMPDIR/project/$1"
    git -C "$BATS_TEST_TMPDIR/project" add "$1"
    git -C "$BATS_TEST_TMPDIR/project" commit -qm "$1"
}

@test "upstream: a novidade do projeto chega e vai para o repositório da pessoa" {
    novidade b dois
    run bash "$STRAW" update
    [ "$status" -eq 0 ]
    [ -f "$BATS_TEST_TMPDIR/src/b" ]
    git -C "$BATS_TEST_TMPDIR/mine.git" cat-file -e main:b
}

@test "upstream: com algo salvo e não enviado, nada é enviado sozinho" {
    cd "$BATS_TEST_TMPDIR/src" || return 1
    echo meu >m && git add m && git commit -qm meu
    novidade b dois
    run bash "$STRAW" update
    [ "$status" -eq 0 ]
    [ -f b ]
    run git -C "$BATS_TEST_TMPDIR/mine.git" cat-file -e main:m
    [ "$status" -ne 0 ]
}

@test "upstream: se as mudanças brigam, nada é alterado" {
    cd "$BATS_TEST_TMPDIR/src" || return 1
    echo meu >a && git commit -qam meu
    novidade a outro
    run bash "$STRAW" update
    [ "$status" -eq 0 ]
    [[ "$output" == *"upstream conflict"* ]]
    [ "$(cat a)" = meu ]
    [ -z "$(git status --porcelain)" ]
}
