# Mapa do código

Como cada parte funciona, por assunto: [especificações](spec/README.md).

## Fluxo

1. `cmd/straw/main.go` monta as dependências (`AppHooks`) e chama `ui.RunApp`.
2. `RunApp` chama `loop`: mede a tela, chama `App.View`, espera tecla ou toque e chama `App.Update`.
3. `Update` devolve uma `Action`. `ActNone` continua; as outras saem do modo raw, fazem o serviço com a saída visível e voltam.

| Ação | O que acontece |
|---|---|
| `ActOpen` | `main.open` roda o que está em `App.Open` (diff, apply, update, doctor...) |
| `ActApply` | `app.Config.Apply(App.Changes)` |
| `ActRun` | `Exec(App.Run)`: clonar, aplicar arquivos, instalar pacotes ou chamar o bash |
| `ActInstall` | instala os pacotes marcados na Loja |
| `ActUninstall` | remove o programa e sai |
| `ActQuit`, `ActExit` | fecha o menu |

**Toque:** ao desenhar, cada tela registra `zone{x0, x1, y, id}`. `App.tap` lê o `id`: nome de aba, `back`, `quit`, `enter`, `item:N`, `cfg:...`, `cfg:bkp:N`, `cfg:rm:N`.

**Rolagem:** as telas montam uma `page` de blocos. `window` mostra o que cabe; `swipe` move o destaque e, nas pontas, rola a página.

## `cmd/`

- `straw/main.go`: menu. `open` faz backup antes do que muda arquivos; `delegate` chama o bash com `STRAW_NO_BIN=1` para não voltar em círculo; `simple` é o menu numerado para quando não há terminal (ou `STRAW_UI_SIMPLE=1`).

## `internal/app` (mexe no sistema)

- `config.go`: opções do `chezmoi.toml`. `Apply` confere os valores, faz backup, grava e roda `chezmoi apply` uma vez. Também os arquivos `emoji`, `store-view` e `theme`.
- `extras.go`: cores do Termux para a prévia, editor do logo e chave SSH (nunca troca uma chave existente).
- `backup.go`: `tar.gz` dos arquivos gerenciados e do `chezmoi.toml`. Não repete cópia igual à última; guarda `Keep` (10). `Restore` salva o estado atual antes e não apaga arquivos criados depois.
- `chezmoi.go`: leitura para Status, Ger. e Fonte. Não grava nada.
- `git.go`: baixar, salvar, enviar e histórico da fonte.
- `mygithub.go`: os passos de "Guardar no meu GitHub" (as perguntas ficam em `cmd/straw/mygithub.go`).
- `catalog.go`: addons, perfis e scripts; quem executa é o bash.
- `add.go`: adicionar um arquivo e guardar a mudança no dotfiles.
- `diff.go`: lê um arquivo de um backup, compara e põe as linhas em volta.
- `logos.go`: os logos próprios e o editor.
- `projects.go`: lista de projetos e validação do endereço (só GitHub por HTTPS).
- `uninstall.go`: backup em `~/straw-backup` e remoção de `programFiles`.

## `internal/ui` (só desenha e interpreta)

Base:

- `app.go`: estado (`App`), tamanho, troca de aba, detecção do teclado aberto.
- `app_run.go`: liga o menu ao programa e trata cada ação.
- `app_update.go`: teclas, toques e o botão Voltar.
- `app_view.go`: monta abas, título, conteúdo e rodapé.
- `run.go`: laço do terminal, desenho só das linhas que mudaram, pausa do toque para o teclado abrir.
- `keys.go`: converte bytes em teclas e toques (mouse SGR; deslizar chega como rolagem).
- `term_linux.go`, `wait_linux.go`: modo raw, tamanho e espera sem consumir CPU.
- `page.go`: blocos, caixas tocáveis, rolagem.
- `card.go`: desenho de caixas e linhas.
- `view.go`: `Theme`, largura de texto, remoção de emojis e a tela de ferramentas.
- `palette.go`: os temas (tabela `schemes`). `screen.go`: fundo do terminal inteiro.
- `tabs.go`, `header.go`: barra de abas, título e barra de baixo.

Telas:

- `home.go`: Início. Também o `HomeItems` do menu numerado.
- `conflict.go`: aplicar pelo menu e a pergunta de sobrescrever.
- `codebox.go`: a caixa onde o código aparece, com número e cores.
- `filestap.go`: o que cada toque nas listas faz, e a leitura (uma vez) do arquivo tocado.
- `files.go`, `detail.go`: Status (com a marcação para aplicar), Ger., Fonte e o conteúdo de um arquivo.
- `filesplit.go`: lista e arquivo lado a lado em tela larga. `github.go`: os botões do git na aba Fonte.
- `store.go`: Loja. `model.go`: lista de pacotes (busca, marcas, instalação).
- `commands.go`: Ferramentas (dentro de Mais). `more.go`: Mais.
- `config.go`, `preview.go`: Config e prévia de cores.
- `backup.go`: Backup. `bkpfiles.go`: a lista de arquivos de uma cópia (pastas, destaque, prévia em tela larga). `diff.go`: o arquivo aberto.
- `hint.go`: linha de dica e Cancelar. `keep.go`: adicionar e guardar. `tour.go`: apresentação. `logos.go`: lista de logos. `prefetch.go`: Status em segundo plano.
- `uninstall.go`: desinstalar (os botões trocam de lugar na segunda confirmação).
- `catalog.go`, `list.go`: perfis, scripts e addons.

## Outros pacotes

| Pacote | O que faz |
|---|---|
| `cli` | subcomandos, tema, emojis e ligação com o gerenciador de pacotes |
| `data` | lê o `straw.json` e detecta o ambiente |
| `doctor` | checagens do ambiente e dos pacotes |
| `pm` | instalar, listar e buscar pacotes (valida o nome antes) |
| `proc` | roda programas sem usar `faccessat2` |
| `tools` | catálogo de pacotes, filtro e lista em texto |

## chezmoi

| Arquivo | O que faz |
|---|---|
| `.chezmoi.toml.tmpl` | perguntas da instalação e valores que sobrevivem ao `init` |
| `.chezmoidata/` | textos (`i18n`), pacotes, fontes, temas, módulos e perfis |
| `.chezmoiscripts/` | instalar pacotes, `bash.bashrc`, configurações do Termux e shell padrão |
| `.chezmoitemplates/` | peças de bash e zsh, por assunto; `t` traduz uma mensagem |
| `.chezmoiexternal.toml.tmpl` | plugins do zsh, fontes e temas fixados por checksum |
| `.chezmoiignore` | o que não vai para o HOME |
| `dot_local/bin/executable_straw` | `straw` em bash, inclusive `update` |
| `dot_local/share/strawdotez/*.tmpl` | gera `straw.json`, `messages.sh` e os `.tsv` |

## Testes, scripts e release

- `*_test.go`: telas testadas sem terminal, com dependências falsas.
- `tests/*.bats`: templates, instalador e `straw` em bash.
- `scripts/testar.sh`: formatação, vet, testes e medidas. `ci-check.sh`: renderiza os templates. `check-i18n.py`: pt e en iguais. `bench.sh`: abertura do shell.
- `.github/workflows/release.yml`: ao publicar uma release, anexa `straw`, `install.sh` e `SHA256SUMS`, com atestado de origem.
