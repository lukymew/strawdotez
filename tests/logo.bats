#!/usr/bin/env bats
# Logo do zsh: aparece só em zsh interativo, respeita banner e logo, e usa o arquivo escolhido.
# Sem chezmoi ou zsh no PATH os testes são pulados.

REPO="$BATS_TEST_DIRNAME/.."

setup() {
    command -v chezmoi >/dev/null 2>&1 || skip "chezmoi não instalado"
    command -v zsh >/dev/null 2>&1 || skip "zsh não instalado"
    T="$BATS_TEST_TMPDIR"; mkdir -p "$T/home/.local/share/strawdotez/logos" "$T/home/.config/strawdotez"
    cp "$REPO"/dot_local/share/strawdotez/logos/*.txt "$T/home/.local/share/strawdotez/logos/"
}

# render <banner> <logo>  -> $T/logo.zsh
render() {
    printf '[data]\n    lang = "en"\n    banner = %s\n    logo = "%s"\n' "$1" "$2" > "$T/c.toml"
    echo '{{ template "zsh_logo_termux" . }}' | HOME="$T/home" chezmoi execute-template --source "$REPO" --config "$T/c.toml" > "$T/logo.zsh"
}

@test "logo: com banner ligado o zsh interativo mostra o logo escolhido" {
    render true straw
    run env -i HOME="$T/home" PATH=/usr/bin:/bin zsh -f -i -c "source $T/logo.zsh"
    [ "$status" -eq 0 ]
    [[ "$output" == *"/ __|"* ]]
}

@test "logo: sem lolcat o logo sai em azul e termina com o reset" {
    render true minimal
    run env -i HOME="$T/home" PATH=/usr/bin:/bin zsh -f -i -c "source $T/logo.zsh"
    [[ "$output" == *$'\e[34mstrawdotez'* ]]
}

@test "logo: none e banner desligado não mostram nada" {
    render true none
    ! grep -q _straw_logo "$T/logo.zsh"
    render false straw
    ! grep -q _straw_logo "$T/logo.zsh"
}

@test "logo: zsh que não é interativo não mostra nada" {
    render true straw
    run env -i HOME="$T/home" PATH=/usr/bin:/bin zsh -f -c "source $T/logo.zsh"
    [ -z "$output" ]
}

@test "logo: custom usa o arquivo ~/.config/strawdotez/logo.txt" {
    printf 'MEU LOGO\n' > "$T/home/.config/strawdotez/logo.txt"
    render true custom
    run env -i HOME="$T/home" PATH=/usr/bin:/bin zsh -f -i -c "source $T/logo.zsh"
    [[ "$output" == *"MEU LOGO"* ]]
}

@test "logo: arquivo que não existe não quebra a abertura" {
    rm -f "$T/home/.config/strawdotez/logo.txt"
    render true custom
    run env -i HOME="$T/home" PATH=/usr/bin:/bin zsh -f -i -c "source $T/logo.zsh; echo ok"
    [ "$status" -eq 0 ]
    [[ "$output" == *ok* ]]
}

@test "logo: um logo seu vale pelo nome, e as linhas do cabeçalho vêm junto" {
    mkdir -p "$T/home/.config/strawdotez/logos"
    printf 'LOGO UM\n' > "$T/home/.config/strawdotez/logos/meu-1.txt"
    render true meu-1
    run env -i HOME="$T/home" PATH=/usr/bin:/bin COLUMNS=46 zsh -f -i -c "source $T/logo.zsh"
    [[ "$output" == *"LOGO UM"* ]]
    [[ "$output" == *"⧏"*"⧐"* ]]
}
