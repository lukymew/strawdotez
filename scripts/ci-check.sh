#!/usr/bin/env bash
# strawdotez: checagens automáticas (rodam no GitHub e no celular)
#   bash scripts/ci-check.sh        (dentro do repositório)
# Precisa de: chezmoi, bash, zsh e python3. Use CHEZMOI=/caminho/chezmoi para outro binário.
set -u
CZ="${CHEZMOI:-chezmoi}"
REPO="$(cd "$(dirname "$0")/.." && pwd)"
export PREFIX="${PREFIX:-/data/data/com.termux/files/usr}"
case "$PREFIX" in /data/data/com.termux*) ;; *) export PREFIX=/data/data/com.termux/files/usr ;; esac
fail=0
tmps=()
trap 'rm -rf "${tmps[@]}"' EXIT
ok()  { printf '  ok   %s\n' "$1"; }
bad() { printf '  ERRO %s\n' "$1"; fail=1; }

echo "== mensagens pt/en"
(cd "$REPO" && python3 scripts/check-i18n.py) && ok "i18n" || bad "i18n: faltam chaves"

echo "== fontes e temas"
(cd "$REPO" && python3 scripts/check-fonts.py) && ok "fonts.yaml e themes.yaml" || bad "fonts.yaml ou themes.yaml"

for lang in pt en; do
    echo "== idioma: $lang"
    H="$(mktemp -d)"; tmps+=("$H")
    if ! HOME="$H" "$CZ" init -S "$REPO" --promptDefaults --promptChoice "Idioma / Language (pt or en)=$lang" >"$H/init.log" 2>&1; then
        bad "init ($lang)"; cat "$H/init.log"; continue
    fi
    ok "init"
    for f in .bashrc .zshrc; do
        if HOME="$H" "$CZ" -S "$REPO" cat "$H/$f" >"$H/$f.out" 2>"$H/err"; then
            ok "renderiza $f"
        else
            bad "renderiza $f"; cat "$H/err"; continue
        fi
    done
    bash -n "$H/.bashrc.out" 2>"$H/err" && ok "bash -n .bashrc" || { bad "bash -n .bashrc"; cat "$H/err"; }
    zsh -n "$H/.zshrc.out" 2>"$H/err" && ok "zsh -n .zshrc" || { bad "zsh -n .zshrc"; cat "$H/err"; }
    D=".local/share/strawdotez"
    for f in messages.sh modules.tsv profiles.tsv straw.json fonts.tsv themes.tsv theme-colors.tsv; do
        HOME="$H" "$CZ" -S "$REPO" cat "$H/$D/$f" >"$H/$f" 2>"$H/err" && [ -s "$H/$f" ] && ok "straw: $f" || { bad "straw: $f"; cat "$H/err"; }
    done
    python3 -m json.tool "$H/straw.json" >/dev/null 2>"$H/err" && ok "straw.json é JSON válido" || { bad "straw.json inválido"; cat "$H/err"; }
    bash -n "$H/messages.sh" 2>"$H/err" && ok "bash -n messages.sh" || { bad "bash -n messages.sh"; cat "$H/err"; }
    awk -F'\t' 'NF != 7 { exit 1 }' "$H/modules.tsv" && awk -F'\t' 'NF != 5 { exit 1 }' "$H/profiles.tsv" && ok "straw: colunas" || bad "straw: colunas"
    for s in "$REPO"/.chezmoiscripts/*.tmpl; do
        n="$(basename "$s")"
        if HOME="$H" "$CZ" -S "$REPO" execute-template <"$s" >"$H/s.sh" 2>"$H/err"; then
            bash -n "$H/s.sh" 2>"$H/err" && ok "script $n" || { bad "script $n (sintaxe)"; cat "$H/err"; }
        else
            bad "script $n (render)"; cat "$H/err"
        fi
    done
done

echo
[ "$fail" = 0 ] && echo "TUDO OK" || echo "FALHOU"
exit "$fail"
