# Recursos por tela, com o código

| | |
|---|---|
| **Situação** | Implementado |
| **Módulos** | `internal/ui`, `internal/app` |
| **Conferido com** | versão 1.11.3 e o que está em Unreleased, 2026-12-24 |

Para cada recurso: o que se vê, onde está o código, como funciona e o que conferir ao mexer.

## GitHub na aba Fonte

Baixar e Histórico, em cima da lista. Salvar e Enviar só aparecem com a opção de Config, Avançado, ligada (`GitSend`, arquivo `git-send`), porque só servem a quem é dono do repositório.

**Código:** `internal/app/git.go`, `internal/ui/github.go`, botão de confirmação em `keep.go`.

1. O botão chega como `git:<ação>` em `filesTap` (`filestap.go`), que chama `gitOpen`.
2. `gitOpen` pede ao `Repo.Git`. Baixar (`pull --ff-only`) e Histórico (`log`) mostram o resultado. Salvar mostra antes `status --porcelain`; Enviar mostra os commits que faltam (`log @{u}..`).
3. Salvar e Enviar ganham um botão que pede o segundo toque; aí `gitDo` roda `commit` (depois de `add -A`) ou `push`.
4. `gitRun` chama `chezmoi git --` sem deixar o git pedir senha (`GIT_TERMINAL_PROMPT=0`, ssh em `BatchMode`) e mata o processo depois de 90 s.

**Regras:** nada é enviado sem o segundo toque. `commit` recusa arquivo **novo** com nome de senha ou chave (`looksSecret`, a mesma lista de Adicionar arquivo).

**Pode falhar:** sem login no GitHub, Enviar mostra o erro do git. Sem nome e e-mail no git, Salvar mostra o erro. Baixar não junta históricos diferentes (`--ff-only`); nesse caso use `straw update`.

**Limite:** a conferência de segredo olha o nome, não o conteúdo.

## Lista e arquivo lado a lado (tablet)

Status, Ger. e Fonte, com 80 colunas ou mais.

**Código:** `internal/ui/filesplit.go`; a lista vem de `fileListPage` (`files.go`) e o arquivo de `codePane` (`filesplit.go`).

- `viewFilesSplit` desenha a lista com a largura da esquerda (`listWidth`), depois o arquivo no resto, e junta com `columns`.
- `pane` tem a própria rolagem (`files.peek`) e desloca as áreas de toque para a direita.
- Cada arquivo é lido uma vez enquanto a aba está aberta (`read1` em `filestap.go`, guardado em `files.seen`). Tocar de novo na aba relê; guardar, adicionar e baixar também limpam.
- O destaque fica sempre na lista, e a direita o acompanha (`followFiles`); numa pasta, mostra o que há dentro. Deslizar sobre o arquivo rola o texto (`splitKey`).
- A caixa está em `codebox.go` e vale também no celular (`viewDetail`); as cores vêm de `highlight.go`. Diferenças mantêm verde e vermelho.

**Ao mexer:** toda tela nova em duas colunas precisa deslocar o `x` das áreas de toque.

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

## Guardar no meu GitHub

Mais, "Guardar no meu GitHub". Roda no terminal, porque o login do `gh` é interativo.

**Código:** `cmd/straw/mygithub.go` (as perguntas), `internal/app/mygithub.go` (os passos), `update_upstream` em `dot_local/bin/executable_straw`.

1. Instala o `gh` (perguntando) e faz o login (perguntando). O menu não vê a senha.
2. Se o `origin` já é da pessoa, só liga Salvar e Enviar.
3. Senão cria um repositório **privado**, deixa o projeto como `upstream`, aponta `origin` para o novo e envia. Se o envio falhar, os endereços voltam. Um repositório que já existe nunca é usado.
4. O `straw update` traz o `upstream` com merge. Conflito: `merge --abort` e aviso. Só envia sozinho se não houver nada esperando o Enviar.

**Ao mexer:** `tests/upstream.bats` e `internal/app/mygithub_test.go`.

**Não testado:** o caminho com o GitHub de verdade.
