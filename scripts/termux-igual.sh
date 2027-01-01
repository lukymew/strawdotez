#!/usr/bin/env bash
# strawdotez: o que o chezmoi gera no Termux continua igual?
#   bash scripts/termux-igual.sh <repo-antes> <repo-depois>
# Renderiza os dois com o PREFIX do Termux, numa HOME temporária, e compara conteúdo, permissões,
# links, o chezmoi.toml gerado e o nome de origem dos scripts. Não executa nada do que é gerado.
# Saída: 0 igual (ou mudança aceita), 1 mudou, 2 o teste não conseguiu rodar.
# Mudança intencional: ponha em TERMUX_ACEITO o código que o teste mostra (no CI: .github/workflows/ci.yml).
# Precisa de chezmoi, python3 e internet (plugins, tema e fonte). Use CHEZMOI=/caminho para outro binário.
set -euo pipefail

erro() { printf 'ERRO: %s\n' "$*" >&2; exit 2; }
[ "$#" = 2 ] || erro "uso: termux-igual.sh <repo-antes> <repo-depois>"
ANTES="$(cd "$1" && pwd)" || erro "pasta não existe: $1"
DEPOIS="$(cd "$2" && pwd)" || erro "pasta não existe: $2"
CZ="${CHEZMOI:-chezmoi}"
command -v "$CZ" >/dev/null 2>&1 || erro "chezmoi não encontrado"

W="$(mktemp -d)"
trap 'rm -rf "$W"' EXIT
umask 022
export PREFIX=/data/data/com.termux/files/usr
unset STRAW_TARGET STRAW_ENV

CASOS="padrao tablet zsh pt sem-extras config-antiga tudo-ligado"

# define <arquivo> <chave> <valor toml>
define() {
    grep -qF "$2 = $3" "$1" && return 0   # já é o padrão: o caso "padrao" cobre
    alterou=1
    sed -i "s|^\([[:space:]]*\)$2 = .*|\1$2 = $3|" "$1"
    grep -qF "$2 = $3" "$1" || erro "a opção '$2' não existe no chezmoi.toml gerado"
}

# renderiza <lado> <repo> <caso>  ->  $W/<lado>/<caso>.lista e $W/<lado>/<caso>/ (arquivos)
renderiza() {
    local lado="$1" repo="$2" caso="$3" saida="$W/$1/$3" lang=en tentativa
    alterou=0
    local -x HOME="$W/home-$1-$3"
    local -x XDG_CONFIG_HOME="$HOME/.config" XDG_DATA_HOME="$HOME/.local/share" XDG_CACHE_HOME="$W/cache"
    local cfg="$XDG_CONFIG_HOME/chezmoi/chezmoi.toml"
    mkdir -p "$saida" "${cfg%/*}"

    if [ "$caso" = config-antiga ]; then
        # instalação de antes da chave target (e das opções que vieram depois)
        printf '[data]\nlang="en"\nname="x"\nemail="a@b.c"\ndevice="cell"\nbanner=false\nhushlogin=true\n' >"$cfg"
    else
        [ "$caso" = pt ] && { lang=pt; alterou=1; }
        "$CZ" init -S "$repo" --promptDefaults --promptChoice "Idioma / Language (pt or en)=$lang" \
            >"$W/log" 2>&1 || { cat "$W/log" >&2; erro "chezmoi init falhou ($lado, $caso)"; }
        grep -qF 'target = "termux"' "$cfg" || erro "o alvo gerado não é termux ($lado, $caso)"
        case "$caso" in
            tablet)      define "$cfg" device '"tablet"' ;;
            zsh)         define "$cfg" shell '"zsh"' ;;
            sem-extras)  define "$cfg" addons_off '"utils net ai"' ;;
            tudo-ligado)
                define "$cfg" theme '"nord"'
                define "$cfg" font '"hack"'
                define "$cfg" keyboard true
                define "$cfg" prompt '"starship"' ;;
        esac
    fi

    for tentativa in 1 2 3; do
        "$CZ" -S "$repo" archive --format=tar >"$saida.tar" 2>"$W/log" && break
        [ "$tentativa" = 3 ] && { cat "$W/log" >&2; erro "chezmoi archive falhou ($lado, $caso)"; }
        sleep 5
    done
    "$CZ" -S "$repo" managed --include=scripts --path-style=source-relative >"$saida.scripts" 2>"$W/log" ||
        { cat "$W/log" >&2; erro "chezmoi managed falhou ($lado, $caso)"; }

    python3 - "$saida" "$cfg" <<'PY' || erro "não consegui listar a saída ($lado, $caso)"
import hashlib, os, re, sys, tarfile

saida, cfg = sys.argv[1], sys.argv[2]
linhas, nomes = [], set()
with tarfile.open(saida + ".tar") as tar:
    for m in tar.getmembers():
        nomes.add(m.name)
        modo = format(m.mode, "o")
        if m.isfile():
            dado = tar.extractfile(m).read()
            linhas.append(f"arquivo {modo} {m.name} {hashlib.sha256(dado).hexdigest()}")
            destino = os.path.normpath(os.path.join(saida, m.name))
            if destino.startswith(saida + os.sep):
                os.makedirs(os.path.dirname(destino), exist_ok=True)
                with open(destino, "wb") as f:
                    f.write(dado)
        elif m.issym():
            linhas.append(f"link {modo} {m.name} -> {m.linkname}")
        else:
            linhas.append(f"pasta {modo} {m.name}")

# o archive tira run_onchange_, before_ etc.: guarda o nome de origem de cada script que gera saída
for origem in open(saida + ".scripts", encoding="utf-8").read().split():
    pasta, nome = os.path.split(origem)
    alvo = re.sub(r"^((run|once|onchange|before|after)_)+", "", nome).removesuffix(".tmpl")
    if os.path.join(pasta, alvo) in nomes:
        linhas.append(f"script {origem}")

with open(cfg, encoding="utf-8") as f:
    linhas += [f"config {i:03d} {l.rstrip()}" for i, l in enumerate(f)]
with open(saida + ".lista", "w", encoding="utf-8") as f:
    f.write("".join(l + "\n" for l in sorted(linhas)))
PY

    # proteções contra um "igual" sem sentido
    grep -q ' \.bashrc ' "$saida.lista" && grep -q ' \.termux/termux\.properties\.cell ' "$saida.lista" &&
        grep -q '^script ' "$saida.lista" || erro "a saída não parece a do Termux ($lado, $caso)"
    if [ "$alterou" = 1 ] && cmp -s <(grep -v '^config ' "$saida.lista") <(grep -v '^config ' "$W/$lado/padrao.lista"); then
        erro "o caso '$caso' saiu igual ao padrão: a opção não teve efeito ($lado)"
    fi
    return 0
}

mudou=0
: >"$W/diferencas"
for caso in $CASOS; do
    renderiza antes "$ANTES" "$caso"
    renderiza depois "$DEPOIS" "$caso"
    n="$(grep -c '^arquivo ' "$W/depois/$caso.lista")"
    if cmp -s "$W/antes/$caso.lista" "$W/depois/$caso.lista"; then
        printf '  ok     %-14s %s arquivos iguais\n' "$caso" "$n"
    else
        mudou=1
        printf '  MUDOU  %s\n' "$caso"
        diff "$W/antes/$caso.lista" "$W/depois/$caso.lista" | grep '^[<>]' >"$W/d" || true
        sed "s/^/$caso /" "$W/d" >>"$W/diferencas"
        sed 's/^/           /' "$W/d" | head -n 20
        diff -ruN "$W/antes/$caso" "$W/depois/$caso" | head -n 60 || true
    fi
done

[ "$mudou" = 0 ] && { echo "TERMUX IGUAL"; exit 0; }
codigo="$(sha256sum "$W/diferencas" | cut -c1-16)"
if [ "${TERMUX_ACEITO:-}" = "$codigo" ]; then
    echo "TERMUX MUDOU, e a mudança foi aceita (TERMUX_ACEITO=$codigo)"
    exit 0
fi
echo "TERMUX MUDOU. Se for intencional, confira a diferença acima e use TERMUX_ACEITO=$codigo"
exit 1
