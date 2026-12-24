# Testes e release

| | |
|---|---|
| **Situação** | Implementado |
| **Módulos** | `tests/`, `scripts/`, `.github/workflows/` |
| **Fontes principais** | `ci.yml`, `release.yml`, `scripts/simular.sh` |
| **Conferido com** | tabela de testes revista em 2026-12-24; o resto, commit `f4a54b7` |

## Para que serve

Conferir antes de chegar no aparelho e publicar os binários.

## Como funciona

| Comando | Confere |
|---|---|
| `go test ./...` | telas e sistema, com dependências falsas |
| `bats tests` | templates, instalador, bash e o `update` com `upstream` (`upstream.bats`) |
| `bash scripts/simular.sh` | instala numa pasta temporária como Termux e Linux e usa o menu |
| CI | os de cima, idiomas, segredos e instalação em Debian 12, Ubuntu 24.04 e Alpine 3.20 |

**Release.** Quem publica é o dono, com `gh release create`; o workflow anexa `straw-linux-amd64`, `straw-linux-arm64`, `install.sh` e `SHA256SUMS`, com atestado de origem.

## Regras

- `docs/dev/CHECKLIST.md` antes de enviar.
- `README.md` e `README.pt-BR.md` mudam juntos.

## O que pode falhar

A simulação não testa o Android de verdade (toque, fuso, permissões, `pkg`). Nos contêineres do CI só a instalação é testada, não o uso do menu.

## O que falta

Testar o menu em Debian e Alpine, não só a instalação.
