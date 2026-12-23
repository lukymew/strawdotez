# Bash e chezmoi

| | |
|---|---|
| **Situação** | Implementado |
| **Módulos** | raiz do repositório |
| **Fontes principais** | `install.sh`, `dot_local/bin/executable_straw`, `.chezmoi.toml.tmpl` |
| **Conferido com** | commit `f4a54b7`, 2026-12-23 |

## Para que serve

Instalar numa máquina vazia e continuar funcionando sem o binário.

## Como funciona

1. `install.sh` instala git e chezmoi, roda `chezmoi init --apply` e baixa o binário, conferindo o sha256.
2. `.chezmoiscripts/` instala pacotes e ajusta o Termux.
3. `.chezmoitemplates/` monta o bash e o zsh.
4. `.chezmoidata/` é a fonte dos textos, pacotes e temas; dela saem o `straw.json` e o `messages.sh`.

`straw update` roda `chezmoi update` e baixa o binário da última release.

## Regras

- Textos novos entram em pt e en (`scripts/check-i18n.py`).
- O bash não ganha recurso novo.
- Os dados do menu são os **instalados**: chave nova só aparece depois de aplicar.

## O que pode falhar

- Binário não baixa: aparece o aviso, e o bash segue. A linha do `curl` acima do aviso diz o motivo.
- Na primeira atualização depois de uma versão antiga, o comando velho ainda roda; repetir `straw update` resolve.
- Arquivo mudado à mão: o chezmoi pergunta antes de sobrescrever.

## O que falta

Funções de ambiente para fora do Termux.
