#!/data/data/com.termux/files/usr/bin/bash
# strawdotez: instalador de uma linha / one-line installer (Termux, Debian, Ubuntu)
#   curl -fsSL https://raw.githubusercontent.com/lukymew/strawdotez/main/install.sh | bash
#   ... | bash -s -- --defaults     (sem perguntas / no questions)
#   ... | bash -s -- --version v1.2.0   (fixa uma versão / pin a version)
set -eu

REPO="${STRAW_REPO:-lukymew/strawdotez}"

case "${LC_ALL:-${LANG:-}}" in
    pt*) L=pt ;;
    *)   L=en ;;
esac

# m "texto em português" "text in English"
m() { if [ "$L" = pt ]; then printf '%s\n' "$1"; else printf '%s\n' "$2"; fi; }

# Baixa o binário straw (Go) para ~/.local/share/strawdotez/bin/straw. É opcional: sem ele o bash segue,
# só 'straw doctor' e 'straw tools' ficam indisponíveis.
# Devolve 0 se instalou, 2 se a release ainda não tem o binário e 1 se o download ou o checksum falhou.
get_straw() {
    local arch base dest tmp want got
    case "$(uname -m)" in
        aarch64|arm64) arch=arm64 ;;
        x86_64|amd64)  arch=amd64 ;;
        *) return 2 ;;
    esac
    if [ -n "$ver" ]; then
        base="${STRAW_BIN_URL:-https://github.com/$REPO/releases/download/$ver}"
    else
        base="${STRAW_BIN_URL:-https://github.com/$REPO/releases/latest/download}"
    fi
    dest="${STRAW_BIN:-$HOME/.local/share/strawdotez/bin/straw}"
    tmp="$(mktemp -d "${TMPDIR:-$HOME}/straw-bin.XXXXXX")" || return 1
    if ! curl -fsSL "$base/SHA256SUMS" -o "$tmp/sums"; then rm -rf "$tmp"; return 1; fi
    want="$(awk -v f="straw-linux-$arch" '$2 == f { print $1 }' "$tmp/sums")"
    if [ -z "$want" ]; then rm -rf "$tmp"; return 2; fi
    if curl -fsSL "$base/straw-linux-$arch" -o "$tmp/bin"; then
        got="$(sha256sum "$tmp/bin" | cut -d' ' -f1)"
        if [ "$got" = "$want" ]; then
            mkdir -p "$(dirname "$dest")"
            install -m 755 "$tmp/bin" "$dest.new" && mv -f "$dest.new" "$dest"
            rm -rf "$tmp"; return 0
        fi
    fi
    rm -rf "$tmp"
    return 1
}

# Antes da primeira aplicação, guarda o que o chezmoi vai sobrescrever em ~/straw-backup/antes-da-instalacao.
# A cópia é montada em .parcial e só ganha o nome final quando está completa; a pasta final nunca é alterada.
# Devolve 0 se está tudo certo (ou não havia o que fazer), 1 se não deu para copiar e 2 se o chezmoi
# não conseguiu listar os arquivos (para listar, ele baixa os externos: sem internet, falha).
backup_originais() { # [cópia do chezmoi.toml de antes do init]
    local raiz="$HOME/straw-backup" lista f
    local fim="$raiz/antes-da-instalacao" parcial="$raiz/antes-da-instalacao.parcial"
    if [ -d "$fim" ]; then
        m "strawdotez: o backup original já existe e não muda: $fim" "strawdotez: the original backup already exists and stays as it is: $fim"
        return 0
    fi
    # já instalado: os arquivos de agora não são mais os originais
    if [ -d "$HOME/.local/share/strawdotez" ]; then
        m "strawdotez: já instalado, não crio backup dos originais." "strawdotez: already installed, not creating a backup of the originals."
        return 0
    fi
    lista="$(chezmoi managed --include=files,symlinks --exclude=externals)" || return 2
    rm -rf "$parcial"   # sobra de uma cópia interrompida: nada foi aplicado ainda, então refaz
    (umask 077; mkdir -p "$parcial/arquivos") || return 1
    chmod 700 "$raiz" || return 1
    : >"$parcial/lista.txt" || return 1
    # o termux.properties não está na lista do chezmoi, mas um script dele o regrava
    while IFS= read -r f; do
        [ -n "$f" ] || continue
        [ -e "$HOME/$f" ] || [ -L "$HOME/$f" ] || continue
        [ -d "$HOME/$f" ] && [ ! -L "$HOME/$f" ] && continue
        (umask 077; mkdir -p "$parcial/arquivos/$(dirname "$f")") || return 1
        cp -P -p "$HOME/$f" "$parcial/arquivos/$f" || return 1
        printf '%s\n' "$f" >>"$parcial/lista.txt" || return 1
    done <<EOF
$lista
.termux/termux.properties
EOF
    # o init regrava o chezmoi.toml: a versão de antes vem de fora
    if [ -n "${1:-}" ] && [ -f "$1" ]; then
        f=.config/chezmoi/chezmoi.toml
        (umask 077; mkdir -p "$parcial/arquivos/.config/chezmoi") || return 1
        cp -p "$1" "$parcial/arquivos/$f" || return 1
        grep -qxF "$f" "$parcial/lista.txt" || printf '%s\n' "$f" >>"$parcial/lista.txt" || return 1
    fi
    script_restaurar >"$parcial/restaurar.sh" || return 1
    mv "$parcial" "$fim" || return 1
    m "strawdotez: seus arquivos de antes foram guardados em $fim" "strawdotez: your previous files were saved in $fim"
    m "  Para voltar: bash $fim/restaurar.sh" "  To bring them back: bash $fim/restaurar.sh"
}

# o restaurar.sh que vai junto do backup
script_restaurar() {
    cat <<'RESTAURAR'
#!/usr/bin/env bash
# strawdotez: devolve os arquivos que existiam antes da instalação / restores the files from before the install.
#   bash restaurar.sh          (pede confirmação / asks first)
#   bash restaurar.sh --sim    (sem perguntar / no question)
# Não apaga o que o strawdotez criou. / Does not delete files strawdotez created.
set -eu
d="$(cd "$(dirname "$0")" && pwd)"
case "${LC_ALL:-${LANG:-}}" in pt*) L=pt ;; *) L=en ;; esac
m() { if [ "$L" = pt ]; then printf '%s\n' "$1"; else printf '%s\n' "$2"; fi; }
if [ "${1:-}" != --sim ]; then
    sed 's/^/  ~\//' "$d/lista.txt"
    m "Devolver estes arquivos? [s/N]" "Restore these files? [y/N]"
    read -r r || r=n
    case "$r" in [sSyY]*) ;; *) m "Nada mudou." "Nothing changed."; exit 0 ;; esac
fi
atual="$(mktemp -d "$HOME/straw-backup/antes-de-restaurar-XXXXXX")"
while IFS= read -r f; do
    orig="$d/arquivos/$f" dest="$HOME/$f"
    [ -e "$orig" ] || [ -L "$orig" ] || continue
    if [ -d "$dest" ] && [ ! -L "$dest" ]; then m "pulei (agora é uma pasta): $f" "skipped (now a folder): $f"; continue; fi
    if [ -e "$dest" ] || [ -L "$dest" ]; then
        mkdir -p "$atual/$(dirname "$f")"
        cp -P -p "$dest" "$atual/$f"
    fi
    mkdir -p "$(dirname "$dest")"
    rm -f "$dest"
    cp -P -p "$orig" "$dest"
done <"$d/lista.txt"
m "Restaurado. O que estava antes ficou em $atual" "Restored. What was there is in $atual"
m "Um 'straw update' pode perguntar se deve sobrescrever estes arquivos." "A 'straw update' may ask whether to overwrite these files."
RESTAURAR
}

# Já havia instalação: traz a versão pedida para a cópia do chezmoi. Nunca descarta alteração local.
# Usa $ver e $ORIGEM. Devolve 1 se não dá para continuar (e já explicou por quê).
atualiza_fonte() { # pasta
    local d="$1" url padrao antes
    url="$(git -C "$d" remote get-url origin 2>/dev/null)" || url=""
    url="${url%/}"; url="${url%.git}"
    case "$url" in
        "${ORIGEM%.git}"|*github.com[:/]"$ORIGEM") ;;
        *) m "strawdotez: $d é de outro repositório (${url:-sem origin}). Não mexi em nada." \
             "strawdotez: $d belongs to another repository (${url:-no origin}). Nothing was changed."
           return 1 ;;
    esac
    if [ -n "$(git -C "$d" status --porcelain)" ]; then
        m "strawdotez: há alterações suas em $d. Não mexi em nada: guarde-as (git stash -u) e rode de novo." \
          "strawdotez: you have changes in $d. Nothing was changed: save them (git stash -u) and run again."
        return 1
    fi
    # commits que só existem aqui se perderiam numa troca de versão. Conferido antes do fetch: um
    # histórico reescrito no repositório não conta como commit seu.
    local head
    head="$(git -C "$d" rev-parse HEAD)" || return 1
    if [ -z "$(git -C "$d" for-each-ref --count=1 --contains HEAD refs/remotes refs/tags)" ] &&
        ! git -C "$d" ls-remote origin 2>/dev/null | grep -q "^$head"; then
        m "strawdotez: há commits seus em $d que não estão no repositório. Não mexi em nada." \
          "strawdotez: $d has commits that are not in the repository. Nothing was changed."
        return 1
    fi
    if ! git -C "$d" fetch -q --tags origin; then
        [ -z "$ver" ] || git -C "$d" rev-parse -q --verify "refs/tags/$ver" >/dev/null || {
            m "strawdotez: não consegui baixar a versão $ver (sem internet?)." "strawdotez: could not download version $ver (offline?)."
            return 1
        }
        m "strawdotez: não consegui atualizar (sem internet?); sigo com o que já está baixado." \
          "strawdotez: could not update (offline?); going on with what is already downloaded."
    fi
    antes="$(git -C "$d" symbolic-ref -q --short HEAD || git -C "$d" rev-parse HEAD)"
    if [ -n "$ver" ]; then
        git -C "$d" rev-parse -q --verify "refs/tags/$ver" >/dev/null || {
            m "strawdotez: a versão $ver não existe." "strawdotez: version $ver does not exist."
            return 1
        }
        git -C "$d" checkout -q --detach "refs/tags/$ver" || return 1
    else
        padrao="$(git -C "$d" symbolic-ref -q --short refs/remotes/origin/HEAD)" || padrao=origin/main
        padrao="${padrao#origin/}"
        # sem o branch (origem sem branches) não há para onde atualizar
        git -C "$d" rev-parse -q --verify "refs/remotes/origin/$padrao" >/dev/null || return 0
        if git -C "$d" rev-parse -q --verify "refs/heads/$padrao" >/dev/null; then
            git -C "$d" checkout -q "$padrao" || return 1
        else
            git -C "$d" checkout -q -b "$padrao" --track "origin/$padrao" || return 1
        fi
        git -C "$d" merge -q --ff-only "origin/$padrao" || {
            m "strawdotez: a cópia em $d tem commits seus. Não atualizei." "strawdotez: the copy in $d has commits of yours. Not updated."
            return 1
        }
    fi
    # versões antigas gravam por cima do bash.bashrc e do termux.properties sem perguntar
    if [ "$TARGET" = termux ] && [ ! -f "$d/.chezmoitemplates/termux_guarda" ]; then
        local r=n
        m "strawdotez: a versão $ver grava por cima do bash.bashrc e do termux.properties sem perguntar. Continuar? [s/N]" \
          "strawdotez: version $ver overwrites bash.bashrc and termux.properties without asking. Go on? [y/N]"
        if { : </dev/tty; } 2>/dev/null; then read -r r </dev/tty || r=n; fi
        case "$r" in
            [sSyY]*) guarda_termux || { git -C "$d" checkout -q "$antes"; return 1; } ;;
            *) git -C "$d" checkout -q "$antes"
               m "strawdotez: não troquei de versão." "strawdotez: the version was not changed."
               return 1 ;;
        esac
    fi
}

guarda_termux() {
    local c="$HOME/straw-backup/copias" f
    (umask 077; mkdir -p "$c") || return 1
    for f in "${PREFIX:-}/etc/bash.bashrc" "$HOME/.termux/termux.properties"; do
        [ -f "$f" ] || continue
        cp -p "$f" "$c/${f##*/}.$(date +%Y%m%d-%H%M%S).$$" || return 1
    done
}

# alvo: Termux, Debian/Ubuntu ou Alpine (proot-distro ou nativo)
TARGET="${STRAW_TARGET:-}"
if [ -z "$TARGET" ]; then
    case "${PREFIX:-}" in
        /data/data/com.termux*) TARGET=termux ;;
        *)
            ids=""
            [ -r /etc/os-release ] && ids="$(sed -n 's/^ID=//p;s/^ID_LIKE=//p' /etc/os-release | tr -d '"' | tr '\n' ' ')"
            case "$ids" in
                *debian*|*ubuntu*) TARGET=debian ;;
                *alpine*) TARGET=alpine ;;
                *) TARGET=unknown ;;
            esac ;;
    esac
fi
case "$TARGET" in
    termux|debian|alpine) ;;
    *) m "strawdotez: ambiente não suportado (só Termux, Debian, Ubuntu e Alpine)." "strawdotez: unsupported environment (only Termux, Debian, Ubuntu and Alpine)."; exit 1 ;;
esac

defaults=0
ver="${STRAW_VERSION:-}"
while [ "$#" -gt 0 ]; do
    case "$1" in
        -d|--defaults) defaults=1 ;;
        -v|--version)  shift; ver="${1:-}" ;;
        -h|--help) m "uso: install.sh [--defaults] [--version vX.Y.Z]" "usage: install.sh [--defaults] [--version vX.Y.Z]"; exit 0 ;;
    esac
    shift
done
if [ -n "$ver" ]; then
    if ! [[ "$ver" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
        m "strawdotez: versão inválida '$ver' (use algo como v1.2.0)." "strawdotez: invalid version '$ver' (use something like v1.2.0)."
        exit 1
    fi
    m "strawdotez: instalando a versão $ver (fixada: 'straw update' não atualiza; rode o instalador de novo para trocar)." "strawdotez: installing version $ver (pinned: 'straw update' will not move it; run the installer again to change)."
fi

if [ "$TARGET" = termux ]; then
    if ! command -v chezmoi >/dev/null 2>&1 || ! command -v git >/dev/null 2>&1; then
        m "strawdotez: instalando chezmoi e git..." "strawdotez: installing chezmoi and git..."
        pkg install -y chezmoi git
    fi
else
    # no proot o TMPDIR herdado pode apontar para uma pasta que não existe; o chezmoi grava os scripts lá
    { [ -n "${TMPDIR:-}" ] && [ -d "$TMPDIR" ] && [ -w "$TMPDIR" ]; } || export TMPDIR=/tmp
    sudo=""
    [ "$(id -u)" != 0 ] && command -v sudo >/dev/null 2>&1 && sudo=sudo
    if [ "$TARGET" = alpine ]; then
        # o Alpine vem só com o BusyBox: o instalador precisa de bash, git, curl e certificados
        if ! command -v git >/dev/null 2>&1 || ! command -v curl >/dev/null 2>&1; then
            m "strawdotez: instalando git e curl..." "strawdotez: installing git and curl..."
            $sudo apk add -q --no-cache git curl ca-certificates
        fi
        $sudo apk add -q --no-cache bash >/dev/null 2>&1 || true
    elif ! command -v git >/dev/null 2>&1; then
        m "strawdotez: instalando git..." "strawdotez: installing git..."
        $sudo apt-get update -qq && $sudo apt-get install -y -qq git
    fi
    export PATH="$HOME/.local/bin:$PATH"
    if ! command -v chezmoi >/dev/null 2>&1 && [ "$TARGET" = alpine ]; then
        m "strawdotez: instalando o chezmoi (apk)..." "strawdotez: installing chezmoi (apk)..."
        $sudo apk add -q --no-cache chezmoi >/dev/null 2>&1 || true
    fi
    if ! command -v chezmoi >/dev/null 2>&1; then
        m "strawdotez: instalando o chezmoi (instalador oficial)..." "strawdotez: installing chezmoi (official installer)..."
        mkdir -p "$HOME/.local/bin"
        sh -c "$(curl -fsSL https://get.chezmoi.io)" -- -b "$HOME/.local/bin"
    fi
fi

# o init não mexe nos arquivos; o backup vem entre ele e o apply
cfg_antes=""
if [ ! -d "$HOME/straw-backup/antes-da-instalacao" ] && [ ! -d "$HOME/.local/share/strawdotez" ]; then
    # fica fora da pasta .parcial para sobreviver a uma interrupção; a marca "nao-existia" evita que
    # uma segunda tentativa tome por original o arquivo que o próprio instalador criou
    cfg_antes="$HOME/straw-backup/chezmoi.toml.antes"
    if [ ! -f "$cfg_antes" ] && [ ! -f "$cfg_antes.nao-existia" ]; then
        if [ -f "$HOME/.config/chezmoi/chezmoi.toml" ]; then
            (umask 077; mkdir -p "$HOME/straw-backup" && cp -p "$HOME/.config/chezmoi/chezmoi.toml" "$cfg_antes.tmp") &&
                mv "$cfg_antes.tmp" "$cfg_antes"
        else
            (umask 077; mkdir -p "$HOME/straw-backup" && : >"$cfg_antes.nao-existia")
        fi || { m "strawdotez: não consegui preparar o backup; nada foi alterado." "strawdotez: could not prepare the backup; nothing was changed."; exit 1; }
    fi
fi

ORIGEM="${STRAW_SRC:-$REPO}"
args=(init)
fonte="$(chezmoi source-path 2>/dev/null)" || fonte=""
if [ -n "$fonte" ] && [ -d "$fonte/.git" ]; then
    atualiza_fonte "$fonte" || exit 1
    repo=()   # a cópia já está na versão certa
else
    [ -n "$ver" ] && args+=(--branch "$ver")
    repo=("$ORIGEM")
fi
if [ "$defaults" = 1 ] || ! { : </dev/tty; } 2>/dev/null; then
    # sem terminal ou pedido --defaults: usa os padrões, mantendo o idioma do sistema
    args+=(--promptDefaults --promptChoice "Idioma / Language (pt or en)=$L")
    m "strawdotez: usando as respostas padrão." "strawdotez: using default answers."
    chezmoi "${args[@]}" ${repo[@]+"${repo[@]}"}
    com_tty=0
else
    # curl | bash ocupa o stdin: as perguntas são lidas do terminal
    chezmoi "${args[@]}" ${repo[@]+"${repo[@]}"} </dev/tty
    com_tty=1
fi

rc=0
backup_originais "$cfg_antes" || rc=$?
if [ "$rc" = 2 ]; then
    m "strawdotez: não consegui baixar o que falta (sem internet?); nenhum arquivo foi aplicado. Veja o erro acima e rode de novo." \
        "strawdotez: could not download what is missing (offline?); no file was applied. See the error above and run it again."
    exit 1
elif [ "$rc" != 0 ]; then
    m "strawdotez: o backup falhou; nenhum arquivo foi aplicado. Libere espaço e rode de novo." \
        "strawdotez: the backup failed; no file was applied. Free some space and run it again."
    exit 1
fi

# rodar o instalador é querer o programa de volta, mesmo depois de desinstalar pelo menu
rm -f "$HOME/.config/strawdotez/uninstalled"

rc=0
if [ "$com_tty" = 1 ]; then chezmoi apply </dev/tty || rc=$?; else chezmoi apply || rc=$?; fi
if [ "$rc" != 0 ]; then
    m "strawdotez: a aplicação parou. Se você editou um arquivo, ele não foi sobrescrito: rode o instalador num terminal para escolher." \
      "strawdotez: applying stopped. If you edited a file, it was not overwritten: run the installer in a terminal to choose."
    exit "$rc"
fi

rc=0; get_straw || rc=$?
if [ "$rc" = 0 ]; then
    rm -f "$HOME/.local/bin/straw-ui"   # binário antigo, hoje dentro do straw
    m "strawdotez: straw (Go) instalado; o 'straw' abre a tela inicial nova." "strawdotez: straw (Go) installed; 'straw' now opens the new home screen."
else
    m "strawdotez: não foi possível baixar o straw (Go). O bash continua funcionando; só 'straw doctor' e 'straw tools' ficam indisponíveis." "strawdotez: could not download straw (Go). Bash keeps working; only 'straw doctor' and 'straw tools' are unavailable."
fi

# o que ficou instalado e o que fazer depois (lido da configuração que o chezmoi gravou)
cfgval() { sed -n "s/^[[:space:]]*$1 = \"\(.*\)\"[[:space:]]*$/\1/p" "$HOME/.config/chezmoi/chezmoi.toml" 2>/dev/null | head -n 1; }
c_dev="$(cfgval device)"; c_shell="$(cfgval shell)"
pend="$HOME/.cache/strawdotez/pkg-failed"
printf '\n'
if [ -f "$pend" ]; then
    m "strawdotez: terminou, mas estes pacotes NÃO instalaram:" "strawdotez: finished, but these packages did NOT install:"
    sed '1d;s/^/  - /' "$pend"
    m "  Rode o instalador de novo para tentar outra vez." "  Run the installer again to retry."
else
    m "strawdotez: pronto!" "strawdotez: done!"
fi
if [ -n "$c_dev" ] || [ -n "$c_shell" ]; then
    m "  Perfil: ${c_dev:-cell}  |  Shell: ${c_shell:-bash}" "  Profile: ${c_dev:-cell}  |  Shell: ${c_shell:-bash}"
fi
printf '\n'
m "Próximos passos:" "Next steps:"
if [ "$TARGET" = termux ]; then
    m "  1. Abra uma sessão nova do Termux para ver o resultado." "  1. Open a new Termux session to see the result."
else
    m "  1. Rode 'exec bash' ou abra uma sessão nova para ver o resultado." "  1. Run 'exec bash' or open a new session to see the result."
fi
m "  2. Rode 'straw' para escolher ferramentas, perfis e scripts." "  2. Run 'straw' to pick tools, profiles and scripts."
m "  3. 'straw config' muda tema, fonte, prompt e idioma." "  3. 'straw config' changes theme, font, prompt and language."
m "  4. 'straw doctor' confere se está tudo certo." "  4. 'straw doctor' checks that everything is fine."
[ ! -f "$pend" ] || exit 1
