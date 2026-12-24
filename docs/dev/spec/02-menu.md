# Menu

| | |
|---|---|
| **Situação** | Implementado |
| **Módulos** | `internal/ui` |
| **Fontes principais** | `app_run.go`, `app_update.go`, `app_view.go`, `page.go`, `bkpfiles.go` |
| **Conferido com** | versão 1.11.5, 2026-12-24 |

## Para que serve

Usar tudo pelo toque, num celular em pé, sem tela cheia e sem som.

## Como funciona

**Abas** (8): Início, Status, Ger., Scripts, Loja, Config, Backup e Mais. A aba Scripts é o próprio catálogo: Voltar leva ao Início.

1. `loop` desenha com `App.View` e espera tecla ou toque.
2. Cada tela registra áreas tocáveis (`zone`); `App.tap` decide pelo `id`.
3. `App.Update` devolve uma ação. `ActNone` continua; as outras saem para o terminal.

**Confirmar.** O que muda arquivos pede um segundo toque. Enquanto espera, a linha de dica vira **Cancelar**.

**Sem sair do menu.** Ligar e desligar um extra roda escondido (`Choice.Quiet`). Se falhar ou o chezmoi precisar perguntar, repete no terminal.

**Deslizar.** Move o destaque ou só rola, conforme a aba (Config). Na lista de arquivos do Backup, move o destaque de arquivo em arquivo.

### Larguras

| Largura | O que muda |
|---|---|
| qualquer | celular: uma coluna |
| 60 ou mais | Config fica numa coluna de 60, no meio |
| 70 ou mais de espaço para as diferenças | cópia e atual lado a lado |
| 80 ou mais | Backup, Status e Ger.: lista à esquerda, arquivo à direita |

## Regras

- Nunca passar da altura da tela: o toque cairia no lugar errado.
- O texto de um arquivo passa por `printable`, para não mandar comando ao terminal.
- Emojis desligados por padrão.
- Só redesenhar quando algo muda.

## O que pode falhar

Em tela baixa (menos de 24 linhas) a dica só aparece para cancelar; a barra de título some antes do conteúdo.

## O que falta

Busca nas listas, modo somente leitura, ligar extras com aviso de "aplicando".
