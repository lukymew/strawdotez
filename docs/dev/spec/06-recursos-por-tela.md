# Recursos por tela, com o código

| | |
|---|---|
| **Situação** | Implementado |
| **Módulos** | `internal/ui`, `internal/app` |
| **Conferido com** | versão 1.11.5, 2026-12-24 |

Para cada recurso: o que se vê, onde está o código, como funciona e o que conferir ao mexer.

## Lista e arquivo lado a lado (tablet)

Status e Ger., com 80 colunas ou mais.

**Código:** `internal/ui/filesplit.go`; a lista vem de `fileListPage` (`files.go`) e o arquivo de `codePane` (`filesplit.go`).

- `viewFilesSplit` desenha a lista com a largura da esquerda (`listWidth`), depois o arquivo no resto, e junta com `columns`.
- `pane` tem a própria rolagem (`files.peek`) e desloca as áreas de toque para a direita.
- Cada arquivo é lido uma vez enquanto a aba está aberta (`read1` em `filestap.go`, guardado em `files.seen`). Tocar de novo na aba relê; guardar, adicionar e baixar também limpam.
- O destaque fica sempre na lista, e a direita o acompanha (`followFiles`); numa pasta, mostra o que há dentro. Deslizar sobre o arquivo rola o texto (`splitKey`).
- A caixa está em `codebox.go` e vale também no celular (`viewDetail`); as cores vêm de `highlight.go`. Diferenças mantêm verde e vermelho.

**Ao mexer:** toda tela nova em duas colunas precisa deslocar o `x` das áreas de toque.

## Aba Scripts

**Código:** `catalog.go` (ui) e `app/catalog.go`; a aba está em `tabs.go`.

- `show` abre o catálogo assim que a aba é escolhida.
- A lista junta os scripts seus (`~/Scripts`) e os do projeto; os seus têm prioridade no mesmo nome.
- Rodar e criar são feitos pelo bash, no terminal.

## Loja

**Código:** `store.go`, `model.go`, `profiles.go`.

- Dois segmentos: Pacotes e Perfis. A prévia mostra o comando antes de instalar.

## Arquivos de um backup

**Código:** `bkpfiles.go`, `backup.go`, `diff.go` (ui) e `app/diff.go`.

- `tree` monta as pastas; só as que têm mudança começam abertas.
- `app.Backups.Read` devolve diferenças e texto numa leitura só, e guarda a última cópia aberta.
- `Context` põe 2 linhas iguais em volta de cada mudança; `⋯` marca o que foi pulado.

## Pacotes dentro de um perfil

**Código:** `profiles.go`.

- `profileRows` é a lista de paradas do destaque: perfil, botões, pacotes e o botão do pacote aberto.
- `packageRow` mostra o pacote; `pkgInfo` tira a descrição do catálogo da Loja.
- Instalar um pacote é o mesmo `Choice{Pkgs}` do perfil, com um pacote só.

## Ligar e desligar um extra

**Código:** `catalog.go` (`runChoice`) e `cmd/straw/main.go` (`hooks.Quiet`).

- `Choice.Quiet` roda o bash escondido, com `STRAW_QUIET=1` (o chezmoi não pergunta nada).
- Se falhar, o menu repete a ação no terminal, para a pergunta aparecer. Acontece quando há arquivo mudado à mão.

## Largura dos símbolos

`runeCells` (`view.go`) diz quantas colunas cada caractere ocupa. Um valor errado entorta a borda da caixa; `view_width_test.go` cobre os símbolos usados.

## Aplicar sem sair do menu

**Código:** `internal/ui/conflict.go`; quem roda o chezmoi é `hooks.Quiet` (`cmd/straw/main.go`).

- `applyMarked` lê o status de novo. Arquivo com as duas colunas preenchidas (`File.Conflict`) entra na fila de perguntas.
- A pergunta usa a mesma caixa do detalhe, com os botões no alto. Sobrescrever, Pular, Sobrescrever todos e Cancelar.
- Depois das respostas, `chezmoi apply --force` só com os arquivos aceitos, com cópia antes. Se der erro, roda no terminal.
- O Aplicar do Início (`applyAll`) segue o mesmo caminho, a não ser que haja script para rodar.

**Ao mexer:** `--force` só pode receber arquivo que não precisava de pergunta ou que foi aceito.
