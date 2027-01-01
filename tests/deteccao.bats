#!/usr/bin/env bats
# O sistema é detectado só em dois lugares, que rodam antes de existir qualquer dado: o install.sh e o
# .chezmoi.toml.tmpl. Eles têm de concordar; o straw (bash e Go) só lê o que o chezmoi gravou.

REPO="$BATS_TEST_DIRNAME/.."

setup() {
    command -v chezmoi >/dev/null 2>&1 || skip "chezmoi não instalado"
    T="$BATS_TEST_TMPDIR"; mkdir -p "$T/home"
    export HOME="$T/home"
    unset STRAW_TARGET PREFIX
}

pelo_instalador() { # ID ID_LIKE
    printf 'ID=%s\nID_LIKE="%s"\n' "$1" "$2" >"$T/os-release"
    sed -n '/^TARGET="${STRAW_TARGET:-}"/,/^fi$/p' "$REPO/install.sh" | sed "s|/etc/os-release|$T/os-release|g" >"$T/det.sh"
    bash -c ". '$T/det.sh'; echo \"\$TARGET\""
}

pelo_chezmoi() { # ID ID_LIKE
    chezmoi execute-template --init --source "$REPO" --config /dev/null --config-format toml \
        --promptChoice "Idioma / Language (pt or en)=en" --promptString "Your name for git (optional: Enter skips)=x,Your email for git (optional: Enter skips)=a@b.c" \
        --override-data "{\"chezmoi\":{\"osRelease\":{\"id\":\"$1\",\"idLike\":\"$2\"}}}" \
        <"$REPO/.chezmoi.toml.tmpl" | sed -n 's/^ *target = "\(.*\)"$/\1/p'
}

@test "detecção: install.sh e chezmoi concordam" {
    while read -r id like alvo; do
        [ "$like" != - ] || like=""
        a="$(pelo_instalador "$id" "$like")"
        b="$(pelo_chezmoi "$id" "$like")"
        echo "$id: instalador=$a chezmoi=$b"
        [ "$a" = "$alvo" ]
        [ "$b" = "$alvo" ]
    done <<F
debian - debian
ubuntu debian debian
kali debian debian
pop ubuntu debian
alpine - alpine
F
}

@test "detecção: o straw não lê o /etc/os-release, só o que o chezmoi gravou" {
    ! grep -q 'os-release' "$REPO/dot_local/bin/executable_straw"
    ! grep -rq --include='*.go' '/etc/os-release' "$REPO/internal" "$REPO/cmd"
    printf '[data]\nlang="en"\nname="x"\nemail="a@b.c"\ndevice="cell"\ntarget="alpine"\n' >"$T/c.toml"
    mkdir -p "$T/data"
    for f in messages.sh straw.json; do
        chezmoi execute-template --source "$REPO" --config "$T/c.toml" <"$REPO/dot_local/share/strawdotez/$f.tmpl" >"$T/data/$f"
    done
    grep -qx 'STRAW_DATA_TARGET="alpine"' "$T/data/messages.sh"
    grep -q '"target": "alpine"' "$T/data/straw.json"
    run env STRAW_DIR="$T/data" STRAW_ENV= bash -c 'source <(sed "/^case \"\${1:-}\"/,\$d" "$1"); echo "$KEY"' _ "$REPO/dot_local/bin/executable_straw"
    [ "$output" = apk ]
}
