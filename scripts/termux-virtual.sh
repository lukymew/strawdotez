#!/data/data/com.termux/files/usr/bin/bash
# strawdotez: instala no Termux da imagem oficial termux/termux-docker troca tema e fonte com e sem
# internet e confere os dados de quem usa. Só para contêiner: apaga e troca arquivos da HOME. Uso (no CI):
#   docker run --rm -v "$PWD:/src:ro" termux/termux-docker:x86_64 bash /src/scripts/termux-virtual.sh
set -euo pipefail

passo() { printf '\n== %s\n' "$*"; }
falha() { echo "FALHOU: $*" >&2; exit 1; }
[ -f /.dockerenv ] || falha "só roda dentro de um contêiner"

passo "pacotes base"
pkg update </dev/null || falha "pkg update"
# a imagem pode estar atrás do repositório: atualiza antes, senão os binários novos não ligam
pkg upgrade -y -o Dpkg::Options::=--force-confnew </dev/null >/dev/null || falha "pkg upgrade"
pkg install -y chezmoi git </dev/null >/dev/null || falha "pkg install"

# o contêiner não tem os certificados do Android, que o chezmoi (Go) usa no celular
export SSL_CERT_FILE="$PREFIX/etc/tls/cert.pem"
[ -s "$SSL_CERT_FILE" ] || falha "sem certificados em $SSL_CERT_FILE"

passo "instalador num Termux com .bashrc que já existia"
git config --global --add safe.directory '*'
echo "meu bashrc" >"$HOME/.bashrc"
cp -r /src "$HOME/work"
STRAW_SRC="$HOME/work" LANG=en_US.UTF-8 bash "$HOME/work/install.sh" --defaults </dev/null
B="$HOME/straw-backup/antes-da-instalacao"
[ "$(cat "$B/arquivos/.bashrc")" = "meu bashrc" ] || falha "o backup do .bashrc"
# o bash.bashrc de fábrica é reconhecido: gravado sem perguntar, com cópia
cmp -s "$PREFIX/etc/bash.bashrc" "$HOME/.local/share/strawdotez/bashrc.applied" || falha "o bash.bashrc não foi aplicado"
ls "$HOME"/straw-backup/copias/bash.bashrc.* >/dev/null || falha "sem cópia do bash.bashrc"

CFG="$HOME/.config/chezmoi/chezmoi.toml"
COR="$HOME/.termux/colors.properties"
FONTE="$HOME/.termux/font.ttf"
STRAW="$HOME/.local/bin/straw"
export STRAW_NO_BIN=1
soma() { sha256sum "$CFG" "$COR" "$FONTE" 2>&1 || true; }
sem_rede() { https_proxy=http://127.0.0.1:1 HTTPS_PROXY=http://127.0.0.1:1 "$@"; }

passo "com internet: tema nord"
bash "$STRAW" config set theme nord
grep -q 'theme = "nord"' "$CFG" && [ -f "$COR" ] || falha "a troca de tema com internet"

for troca in "theme dracula" "font hack"; do
    passo "sem internet: $troca"
    antes="$(soma)"
    # shellcheck disable=SC2086
    if sem_rede bash "$STRAW" config set $troca; then falha "$troca devia ter falhado"; fi
    [ "$(soma)" = "$antes" ] || falha "$troca mudou arquivos"
    chezmoi apply --no-tty || falha "o apply seguinte ficou quebrado"
done

passo "dados: nome com #, backup antes de mudar e desinstalação"
mkdir -p "$HOME/Scripts" "$HOME/.config/strawdotez"
echo 'echo oi' >"$HOME/Scripts/meu.sh"
echo 'alias a=b' >"$HOME/.config/strawdotez/local.sh"
bash "$STRAW" config set name 'Ana #1'
[ "$(cd "$HOME" && git config --global --includes user.name)" = 'Ana #1' ] || falha "o nome no git"
ultima=""
for f in "$HOME"/.local/share/strawdotez/backups/*.tar.gz; do ultima="$f"; done
conteudo="$(tar -tzf "$ultima")"
for f in Scripts/meu.sh .config/strawdotez/local.sh .config/chezmoi/chezmoi.toml .bashrc; do
    grep -qxF "$f" <<<"$conteudo" || falha "fora do backup: $f"
done
: >"$HOME/.config/strawdotez/uninstalled"
rm "$STRAW"
chezmoi apply --no-tty </dev/null || falha "apply depois de desinstalar"
[ ! -e "$STRAW" ] || falha "o apply trouxe o straw de volta"

echo; echo "TERMUX VIRTUAL OK"
