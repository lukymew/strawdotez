#!/usr/bin/env bats
# Rodar o instalador de novo atualiza ou troca de versão, sem descartar nada seu.
# O "GitHub" é uma cópia local do repositório. Precisa de chezmoi, git e internet (plugins do zsh).

REPO="$BATS_TEST_DIRNAME/.."

setup() {
    command -v chezmoi >/dev/null 2>&1 || skip "chezmoi não instalado"
    T="$BATS_TEST_TMPDIR"; O="$T/origem"; mkdir -p "$T/home" "$T/stub" "$O"
    (cd "$REPO" && tar -cf - --exclude=./.git .) | tar -xf - -C "$O"
    export HOME="$T/home" STRAW_TARGET=debian STRAW_SRC="$O" LANG=C LC_ALL=C
    export GIT_AUTHOR_NAME=x GIT_AUTHOR_EMAIL=a@b.c GIT_COMMITTER_NAME=x GIT_COMMITTER_EMAIL=a@b.c
    unset XDG_CONFIG_HOME XDG_DATA_HOME XDG_CACHE_HOME
    printf '#!/bin/sh\necho "install ok installed"\n' >"$T/stub/dpkg-query"
    printf '#!/bin/sh\nexit 0\n' >"$T/stub/chsh"
    printf '#!/bin/sh\nexit 1\n' >"$T/stub/curl"
    chmod +x "$T/stub/"*
    export PATH="$T/stub:$PATH"
    git init -q -b main "$O"
    publica um; git -C "$O" tag v0.0.1
    F="$HOME/.local/share/chezmoi"
}

publica() { # conteúdo do arquivo ~/.marca
    echo "$1" >"$O/dot_marca"
    git -C "$O" add -A && git -C "$O" commit -qm "$1"
}
instala() { setsid --wait bash "$REPO/install.sh" --defaults "$@" </dev/null; }

@test "atualizar: rodar de novo traz o que há de novo" {
    instala
    publica dois
    run instala
    echo "$output"
    [ "$status" -eq 0 ]
    [ "$(cat "$HOME/.marca")" = dois ]
}

@test "atualizar: --version troca de versão e sem ela volta para a última" {
    instala
    publica dois
    run instala --version v0.0.1
    echo "$output"
    [ "$status" -eq 0 ]
    [ "$(cat "$HOME/.marca")" = um ]
    ! git -C "$F" symbolic-ref -q HEAD   # fixada
    run instala
    [ "$status" -eq 0 ]
    [ "$(cat "$HOME/.marca")" = dois ]
    [ "$(git -C "$F" symbolic-ref --short HEAD)" = main ]
}

@test "atualizar: versão que não existe não muda nada" {
    instala
    run instala --version v9.9.9
    [ "$status" -ne 0 ]
    [ "$(cat "$HOME/.marca")" = um ]
}

@test "atualizar: alteração sua na cópia do chezmoi para o instalador" {
    instala
    publica dois
    echo "meu" >"$F/dot_marca"
    run instala
    echo "$output"
    [ "$status" -ne 0 ]
    [ "$(cat "$F/dot_marca")" = meu ]
    [ "$(cat "$HOME/.marca")" = um ]
}

@test "atualizar: commit só seu também não é descartado" {
    instala
    git -C "$F" commit -q --allow-empty -m meu
    publica dois
    run instala
    [ "$status" -ne 0 ]
    [ "$(git -C "$F" log -1 --format=%s)" = meu ]
}

@test "atualizar: cópia de outro repositório não é aplicada" {
    instala
    git -C "$F" remote set-url origin https://example.com/outro.git
    run instala
    echo "$output"
    [ "$status" -ne 0 ]
    [[ "$output" == *"another repository"* ]]
}

@test "atualizar: arquivo da HOME que você editou não é sobrescrito sem perguntar" {
    instala
    echo "meu ajuste" >>"$HOME/.marca"
    publica dois
    run instala
    echo "$output"
    [ "$status" -ne 0 ]
    grep -qx "meu ajuste" "$HOME/.marca"
}

@test "atualizar: sem internet segue com o que já tem" {
    instala
    mv "$O" "$O.fora"
    run instala
    echo "$output"
    [ "$status" -eq 0 ]
    [[ "$output" == *"offline"* ]]
}

@test "atualizar: no Termux, versão sem a proteção só entra com confirmação" {
    instala
    git -C "$O" rm -q .chezmoitemplates/termux_guarda && git -C "$O" commit -qm antiga && git -C "$O" tag v0.0.2
    git -C "$F" fetch -q --tags origin
    eval "$(sed -n '/^atualiza_fonte() {/,/^}/p;/^guarda_termux() {/,/^}/p;/^m() {/p' "$REPO/install.sh")"
    L=en TARGET=termux ver=v0.0.2 ORIGEM="$O"
    rc=0; setsid --wait bash -c "$(declare -f m atualiza_fonte guarda_termux); L=en TARGET=termux ver=v0.0.2 ORIGEM='$O'; atualiza_fonte '$F'" </dev/null >"$T/log" || rc=$?
    cat "$T/log"
    [ "$rc" = 1 ]
    grep -q "without asking" "$T/log"
    [ "$(git -C "$F" symbolic-ref --short HEAD)" = main ]   # voltou para onde estava
}

@test "atualizar: origem em HEAD solto, sem branch (como no CI), não vira 'commit seu'" {
    git -C "$O" checkout -q --detach && git -C "$O" commit -q --allow-empty -m solto && git -C "$O" branch -q -D main
    git -C "$O" tag -d v0.0.1
    instala
    run instala
    echo "$output"
    [ "$status" -eq 0 ]
    [ "$(cat "$HOME/.marca")" = um ]
}
