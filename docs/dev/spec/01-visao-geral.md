# Visão geral

| | |
|---|---|
| **Situação** | Implementado |
| **Módulos** | tudo |
| **Fontes principais** | `cmd/straw/main.go`, `internal/`, `.chezmoidata/` |
| **Conferido com** | versão 1.11.5, 2026-12-24 |

## Para que serve

Dotfiles para Termux, Linux e servidores, com um menu (`straw`) que dispensa saber usar o chezmoi.

## Como funciona

| Camada | Onde | Papel |
|---|---|---|
| Tela | `internal/ui` | desenha e interpreta toque e tecla; não toca no sistema |
| Sistema | `internal/app` | lê e grava arquivos, chama o chezmoi |
| Ligação | `cmd/straw` | monta as dependências e passa para a tela |
| Plano B | `dot_local/bin/executable_straw` | o mesmo comando em bash |

`ui` recebe tudo por interfaces (`Backups`, `Repo`, `Settings`, `Catalog`), então os testes usam versões falsas.

### No aparelho

| Caminho | O que é |
|---|---|
| `~/.local/bin/straw` | comando em bash; abre o binário quando ele existe |
| `~/.local/share/strawdotez/bin/straw` | binário em Go |
| `~/.local/share/strawdotez/` | dados gerados (`straw.json`, `.tsv`) e backups |
| `~/.config/strawdotez/` | escolhas do menu, logos e addons seus |
| `~/.config/chezmoi/chezmoi.toml` | opções do strawdotez |

## Regras

- Sem dependências externas em Go.
- Programas rodam por `internal/proc` (alguns Androids bloqueiam `faccessat2`).
- Nenhum segredo, chave ou e-mail real no repositório.

## O que pode falhar

Sem o binário (download falhou ou arquitetura sem binário), o bash faz o trabalho; recursos novos existem só em Go.

## O que falta

`update` dentro do binário; Perfis, Scripts e addons ainda são executados pelo bash (as telas são em Go).
