#!/usr/bin/env bash
# Testa o código e mede a velocidade neste aparelho. Não muda nada nos seus dotfiles.
# Uso: bash scripts/testar.sh   (compara com a vez anterior)
set -u
cd "$(dirname "$0")/.." || exit 1

tmp="$(mktemp -d)" || exit 1
trap 'rm -rf "$tmp"' EXIT
hist="${STRAW_MEDIDAS:-$HOME/.local/share/strawdotez/medidas.txt}"
new="$tmp/medidas"
falhas=0

check() { # nome, comando...
    local nome="$1"; shift
    if "$@" >"$tmp/log" 2>&1; then
        echo "OK      $nome"
    else
        echo "FALHOU  $nome"; tail -n 15 "$tmp/log"; falhas=$((falhas + 1))
    fi
}

formatado() { local f; f="$(gofmt -l cmd internal)"; echo "$f"; [ -z "$f" ]; }

# mediana de 5 execuções, em milissegundos
mede() { # nome, comando...
    local nome="$1" a b; shift
    command -v "$1" >/dev/null 2>&1 || return 0
    : >"$tmp/t"
    for _ in 1 2 3 4 5; do
        a="$(date +%s%N)"
        "$@" >/dev/null 2>&1 || { echo "FALHOU  $nome"; falhas=$((falhas + 1)); return 0; }
        b="$(date +%s%N)"
        echo $(((b - a) / 1000000)) >>"$tmp/t"
    done
    anota "$nome" "$(sort -n "$tmp/t" | sed -n 3p)" ms
}

anota() { # nome, valor, unidade
    local antes
    antes="$(awk -F'|' -v n="$1" '$1 == n { print $2 }' "$hist" 2>/dev/null)"
    echo "$1|$2" >>"$new"
    printf '%-22s %6s %s%s\n' "$1" "$2" "$3" "${antes:+  (antes $antes)}"
}

echo "== Erros =="
check "formatação" formatado
check "go vet" go vet ./...
check "testes" go test -count=1 ./...

echo "== Velocidade =="
if go build -o "$tmp/straw" ./cmd/straw >"$tmp/log" 2>&1; then
    anota "tamanho do straw" "$(($(wc -c <"$tmp/straw") / 1024))" KB
    mede "abrir o straw" "$tmp/straw" version
else
    echo "FALHOU  compilar"; tail -n 15 "$tmp/log"; falhas=$((falhas + 1))
fi
us="$(go test -run '^$' -bench Tela -benchtime 200x ./internal/ui 2>/dev/null | awk '/^BenchmarkTela/ { printf "%d", $3 / 1000 }')"
[ -n "$us" ] && anota "desenhar a tela" "$us" µs
mede "ver pacotes" dpkg-query -W
mede "lista do backup" chezmoi managed --include=files,symlinks --exclude=externals

if [ "$falhas" -eq 0 ]; then
    mkdir -p "$(dirname "$hist")" && cp "$new" "$hist"
    echo "Tudo certo."
else
    echo "$falhas falha(s). Copie esta saída e mande para análise."
    exit 1
fi
