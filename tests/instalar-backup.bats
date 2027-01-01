#!/usr/bin/env bats
# O instalador guarda o que já existia antes de aplicar. Roda o install.sh de verdade, numa HOME
# temporária, com o alvo Debian (os scripts do Termux só rodam no celular) e sem instalar pacotes.
# Precisa de chezmoi, git e internet (plugins do zsh).

REPO="$BATS_TEST_DIRNAME/.."

setup() {
    command -v chezmoi >/dev/null 2>&1 || skip "chezmoi não instalado"
    T="$BATS_TEST_TMPDIR"
    mkdir -p "$T/home/dots" "$T/stub"
    export HOME="$T/home" STRAW_TARGET=debian STRAW_SRC="$REPO" LANG=C LC_ALL=C
    unset XDG_CONFIG_HOME XDG_DATA_HOME XDG_CACHE_HOME
    # sem pacotes, sem trocar o shell e sem baixar o binário
    printf '#!/bin/sh\necho "install ok installed"\n' >"$T/stub/dpkg-query"
    printf '#!/bin/sh\nexit 0\n' >"$T/stub/chsh"
    printf '#!/bin/sh\nexit 1\n' >"$T/stub/curl"
    chmod +x "$T/stub/"*
    export PATH="$T/stub:$PATH"

    printf 'meu bashrc\nalias oi=ls\n' >"$HOME/.bashrc"
    printf '[user]\n\tname = Eu\n[alias]\n\tlg = log\n' >"$HOME/dots/gitconfig"
    ln -s dots/gitconfig "$HOME/.gitconfig"   # quem já usa dotfiles costuma ter um link
    cp -a "$HOME" "$T/antes"
    B="$HOME/straw-backup/antes-da-instalacao"
}

# sem terminal de controle, como num servidor
instala() { setsid --wait bash "$REPO/install.sh" "$@" </dev/null; }

originais_guardados() {
    cmp "$T/antes/.bashrc" "$B/arquivos/.bashrc"
    [ "$(readlink "$B/arquivos/.gitconfig")" = dots/gitconfig ]
    grep -qx .bashrc "$B/lista.txt"
    grep -qx .gitconfig "$B/lista.txt"
    [ ! -e "$B.parcial" ]
}

@test "backup: instalar sobre .bashrc e .gitconfig guarda os originais (--defaults)" {
    run instala --defaults
    echo "$output"
    [ "$status" -eq 0 ]
    originais_guardados
    ! cmp -s "$T/antes/.bashrc" "$HOME/.bashrc"   # aplicou por cima
    [ ! -L "$HOME/.gitconfig" ]
    [ "$(stat -c %a "$B")" = 700 ]
}

@test "backup: rodar o instalador de novo não toca no original" {
    instala --defaults
    cp -a "$B" "$T/primeiro"
    run instala --defaults
    echo "$output"
    [ "$status" -eq 0 ]
    diff -r --no-dereference "$T/primeiro" "$B"
}

@test "backup: já instalado e sem pasta, não finge que os arquivos são os originais" {
    mkdir -p "$HOME/.local/share/strawdotez"
    rm "$HOME/.gitconfig"
    run instala --defaults
    echo "$output"
    [[ "$output" == *"already installed"* ]]
    [ ! -e "$B" ]
}

@test "backup: interrompido no meio da cópia, nada é aplicado e a próxima vez refaz" {
    mkdir -p "$HOME/.config/chezmoi"
    printf '[data]\n    lang = "pt"\n    meu = "sim"\n' >"$HOME/.config/chezmoi/chezmoi.toml"
    cp "$HOME/.config/chezmoi/chezmoi.toml" "$T/toml"
    # o terceiro cp (o primeiro é o do chezmoi.toml) mata o instalador
    cat >"$T/stub/cp" <<S
#!/bin/sh
echo x >>"$T/cps"
[ "\$(wc -l <"$T/cps")" -ge 3 ] && kill -9 0
exec $(command -v cp) "\$@"
S
    chmod +x "$T/stub/cp"
    run instala --defaults
    echo "$output"
    [ "$status" -ne 0 ]
    [ -d "$B.parcial" ]
    [ ! -e "$B" ]
    cmp "$T/antes/.bashrc" "$HOME/.bashrc"        # nada foi aplicado
    [ -L "$HOME/.gitconfig" ]

    rm "$T/stub/cp"
    echo lixo >"$B.parcial/arquivos/.bashrc"      # a sobra não pode ser aproveitada
    run instala --defaults
    echo "$output"
    [ "$status" -eq 0 ]
    originais_guardados
    cmp "$T/toml" "$B/arquivos/.config/chezmoi/chezmoi.toml"
}

@test "backup: sem chezmoi.toml antes, uma segunda tentativa não guarda o do instalador" {
    printf '#!/bin/sh\nexit 1\n' >"$T/stub/cp"; chmod +x "$T/stub/cp"
    run instala --defaults
    [ "$status" -eq 1 ]
    [ -f "$HOME/.config/chezmoi/chezmoi.toml" ]   # criado pelo init desta tentativa
    rm "$T/stub/cp"
    instala --defaults
    originais_guardados
    ! grep -q chezmoi.toml "$B/lista.txt"
}

@test "backup: se a cópia falha, o instalador para antes de aplicar" {
    printf '#!/bin/sh\nexit 1\n' >"$T/stub/cp"; chmod +x "$T/stub/cp"
    run instala --defaults
    echo "$output"
    [ "$status" -eq 1 ]
    [[ "$output" == *"no file was applied"* ]]
    cmp "$T/antes/.bashrc" "$HOME/.bashrc"
    [ ! -e "$B" ]
}

@test "backup: sem internet, o aviso fala em download, não em espaço, e a próxima vez funciona" {
    export https_proxy=http://127.0.0.1:1 HTTPS_PROXY=http://127.0.0.1:1 NO_PROXY= no_proxy=
    run instala --defaults
    echo "$output"
    [ "$status" -eq 1 ]
    [[ "$output" == *"could not download"* ]]
    [[ "$output" != *"Free some space"* ]]
    cmp "$T/antes/.bashrc" "$HOME/.bashrc"
    [ ! -e "$B" ]
    unset https_proxy HTTPS_PROXY NO_PROXY no_proxy
    instala --defaults
    originais_guardados
}

@test "backup: restaurar.sh devolve os originais, inclusive o link" {
    instala --defaults
    echo "depois" >>"$HOME/.bashrc"
    run bash "$B/restaurar.sh" --sim
    echo "$output"
    [ "$status" -eq 0 ]
    cmp "$T/antes/.bashrc" "$HOME/.bashrc"
    [ "$(readlink "$HOME/.gitconfig")" = dots/gitconfig ]
    cmp "$T/antes/dots/gitconfig" "$HOME/dots/gitconfig"
    grep -q depois "$HOME"/straw-backup/antes-de-restaurar-*/.bashrc
}

@test "backup: restaurar.sh sem confirmação não muda nada" {
    instala --defaults
    cp "$HOME/.bashrc" "$T/aplicado"
    echo n | bash "$B/restaurar.sh"
    cmp "$T/aplicado" "$HOME/.bashrc"
}

@test "backup: guarda o termux.properties, que o chezmoi não lista" {
    mkdir -p "$HOME/.termux"; echo "extra-keys = meu" >"$HOME/.termux/termux.properties"
    printf '#!/bin/sh\necho .bashrc\n' >"$T/stub/chezmoi"; chmod +x "$T/stub/chezmoi"
    m() { echo "$2"; }
    eval "$(sed -n '/^backup_originais() {/,/^}/p;/^script_restaurar() {/,/^}$/p' "$REPO/install.sh")"
    backup_originais
    cmp "$HOME/.termux/termux.properties" "$B/arquivos/.termux/termux.properties"
}
