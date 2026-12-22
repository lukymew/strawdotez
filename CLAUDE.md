# strawdotez: instruções para o Claude Code

## Objetivo
Configuração completa do **Termux** (celular e tablet) gerenciada com chezmoi.
Quem clonar o repo instala tudo com um comando e personaliza na instalação.
O alvo principal é o Termux; o Debian e o Ubuntu (proot-distro) também são suportados. PC com dotfiles completos é outro projeto.

## Princípios
1. Instalação em um comando, rápida e idempotente (rodar de novo não quebra nada).
2. Abertura do shell rápida: meta de bash abaixo de 30ms e zsh abaixo de 50ms.
3. Personalizável por pergunta na instalação (nome, e-mail, perfil celular/tablet).
4. Zero segredos no repo. Nunca fixar nome ou e-mail em arquivo versionado.
5. Bash é o shell principal; o zsh é opcional, mas deve funcionar igual.

## Estrutura
- `.chezmoi.toml.tmpl`: perguntas da instalação; define `.name`, `.email`, `.device`.
- `.chezmoidata/packages.yaml`: lista de pacotes do Termux (fonte única).
- `.chezmoiexternal.toml`: baixa os plugins do zsh do GitHub.
- `.chezmoiscripts/`: instala pacotes (before), copia o bash.bashrc do Termux, aplica o perfil e recarrega as configurações (after).
- `.chezmoitemplates/`: peças reutilizáveis (ver abaixo).
- `dot_bashrc.tmpl` e `dot_zshrc.tmpl`: só montam as peças, em ordem.
- `private_dot_gitconfig` e `create_private_dot_gitconfig-local.tmpl`: git.
- `private_dot_termux/`: `termux.properties.cell` e `.tablet`, cores e fonte.
- `.chezmoidata/straw.yaml`: módulos (com `icon`, `group` cli/dev/net e pacotes por ambiente termux/apt/apk) e perfis (com `icon`) do comando `straw`.
- `dot_local/bin/executable_straw`: o comando `straw` em bash (menu fzf, install, doctor, tools). É a base e o plano B.
- `dot_local/share/strawdotez/`: dados gerados pelo chezmoi para o `straw`: `messages.sh`, `modules.tsv` (7 colunas), `profiles.tsv` (5 colunas) e `straw.json` (para o Go).
- `cmd/straw-ui/` e `internal/{data,doctor,tools,pm}/`: parte em Go que **completa** o bash (`straw doctor` e `straw tools`). Lê o `straw.json`. Hoje completa o bash; a meta (ver `docs/ARCHITECTURE.md`) é substituí-lo por partes, com o bash como plano B.

### Peças em `.chezmoitemplates/`
- Comuns a bash e zsh: `env_common`, `aliases_common`, `aliases_termux`, `functions_utils_termux`, `functions_net_termux`, `functions_termux`, `functions_ai_termux`, `shell_tools_termux` (fzf e zoxide). `shell_common_termux` só agrega as funções e aliases.
- Só bash: `bashrc_termux` e `bash.bashrc_termux` (logo e cabeçalho, copiado para `$PREFIX/etc/bash.bashrc`).
- Só Debian/Ubuntu: `bashrc_linux` (bash enxuto, prompt colorido e `straw`). Comum a todos: `addons_user` (carrega `~/.config/strawdotez/addons/*.sh` e o `local.sh`).
- Só zsh: `zsh_opts_termux`, `zsh_compat_termux`, `zsh_prompt_termux`, `zsh_plugins_termux` e `zsh_logo_termux` (mostra o logo escolhido em `straw config set logo`; os logos prontos ficam em `dot_local/share/strawdotez/logos/*.txt`, e `custom` lê `~/.config/strawdotez/logo.txt`; o bash tem o logo fixo em `bash.bashrc_termux`).

## Como o chezmoi funciona aqui
- O repo é a fonte; `chezmoi apply` junta as peças e escreve **um único** `~/.bashrc` e `~/.zshrc`.
- Prefixos: `dot_` vira `.`; `private_` gera permissão 600; `create_` só cria se o arquivo não existir; `run_onchange_` roda quando o conteúdo do script muda.
- Dados vêm de `.chezmoi.toml.tmpl` e `.chezmoidata/`. O chezmoi usa `missingkey=error`: remover uma chave exige atualizar todos os templates que a usam.
- Depois de mudar `.chezmoi.toml.tmpl`, rode `chezmoi init` para regenerar a configuração.

## Regras de edição
- Plataforma: a detecção fica só em `.chezmoi.toml.tmpl` (variável `.target`: `termux` ou `debian`). Nos templates use `index . "target" | default "termux"`, porque instalações antigas não têm a chave. O que só vale no Termux (`.termux/`, fonte, tema, scripts que usam `$PREFIX` ou `termux-*`) fica atrás desse teste, e o `.chezmoiignore` cobre os arquivos. Não crie outras condicionais de plataforma.
- Alpine: alvo `alpine` (pacotes por `apk` em `packages.yaml`, bash instalado antes pelo `install.sh`). Usa o mesmo `bashrc_linux` do Debian. Foi escrito sem aparelho para testar: o CI (job `containers`) é a validação.
- Os scripts do `straw` usam o shebang do Termux; no Debian/Ubuntu o `.bashrc` define a função `straw` que chama `bash ~/.local/bin/straw`.
- Pacotes só em `.chezmoidata/packages.yaml`, com o nome real do pacote do Termux (confira com `pkg search`).
- Código das peças comuns deve funcionar em **bash e zsh**: evite `read -p` e `read -n`, e prefira `[ ]` e `command -v`. O zsh recebe `unsetopt EQUALS` em `zsh_compat_termux` para aceitar `[ "$1" == "-h" ]`.
- Coisa específica de bash vai em `bashrc_termux`; de zsh, nas peças `zsh_*`.
- Não edite `$PREFIX/etc` direto: use o script em `.chezmoiscripts/`.
- Não adicione `$(...)` ou `eval` na abertura do shell sem medir. Para saídas de ferramentas, use cache (como em `shell_tools_termux`, com cache em `~/.cache`).
- Aliases e funções novos vão no arquivo do assunto, com comentário de uso.
- Mensagens de commit em português, curtas e no imperativo.

## Parte em Go
- Só o que compensa em Go (doctor, navegador com busca). O bash continua sendo a base; o menu principal é bash com fzf.
- Dados vêm do `straw.json`; mensagens do `.chezmoidata/i18n.yaml` (chaves `straw_*`, usadas sem o prefixo no Go).
- `internal/ui`: interface de terminal própria (modo raw via `syscall`, teclas, tela com cores e emojis). Sem dependências externas: o sandbox não alcança `proxy.golang.org` nem `golang.org/x`. `STRAW_UI_SIMPLE=1` usa o modo simples (lista e prompt).
- Antes de adicionar uma, meça o tempo de build no celular.
- Código de sistema (`dpkg`, `apk`, `PATH`) fica atrás da interface `System` para os testes usarem um falso.
- Teste: `gofmt -l .`, `go vet ./...` e `go test ./...` (o CI roda os três). Compilar no celular: `go build -o ~/.local/bin/straw-ui ./cmd/straw-ui`.
- Colunas dos `.tsv` são conferidas em `scripts/ci-check.sh`: mudou a quantidade, ajuste lá e no bash.

Organização (manter limpa e modular):

- Camadas: `internal/ui` chama `internal/app`, que mexe no sistema. Tela não roda comando nem grava arquivo.
- Um arquivo por assunto. Em `internal/ui`: `app.go` (estado), `app_update.go` (teclas e toques), `app_view.go` (desenho), `app_run.go` (laço), `tabs.go`, e um arquivo por aba (`home.go`, `config.go`, `backup.go`, `catalog.go`).
- Arquivo passando de umas 300 linhas é sinal para dividir. Aba nova ganha o próprio arquivo e teste.
- Separar arquivos é um commit; mudar comportamento é outro.

## Como testar (sempre antes de commitar)
    chezmoi -S ~/strawdotez diff
    chezmoi -S ~/strawdotez apply -v
    bash -n ~/.bashrc && zsh -n ~/.zshrc
    zsh -i -c 'type timer; type z'

Medir a abertura (rode duas vezes e use a segunda):

    time (for i in 1 2 3 4 5 6 7 8 9 10; do bash -i -c exit >/dev/null 2>&1; done)
    time (for i in 1 2 3 4 5 6 7 8 9 10; do zsh -i -c exit >/dev/null 2>&1; done)

Teste de instalação limpa, em um HOME temporário:

    export TESTHOME=$(mktemp -d)
    HOME=$TESTHOME chezmoi init --apply lukymew/strawdotez

Se o repo estiver privado, acrescente `GH_CONFIG_DIR=$HOME/.config/gh GIT_CONFIG_GLOBAL=$HOME/.gitconfig` antes de `HOME=`.

## Armadilhas já conhecidas
- `/tmp` não é gravável no Termux: use `$HOME` ou `$TMPDIR`.
- `zsh-autosuggestions` e `zsh-syntax-highlighting` não existem no `pkg`: vêm do `.chezmoiexternal.toml`. O `p7zip` agora se chama `7zip`.
- `eval "$(fzf --bash)"` é lento (registra autocompletar de vários comandos): no bash use só o `key-bindings.bash`.
- O `create_` nunca sobrescreve: para regenerar o `~/.gitconfig-local`, apague-o e rode `chezmoi apply`.
- O `~/.gitconfig` é gerenciado: não use `git config --global` para a identidade. Ela vem do `.gitconfig-local`, gerado pelas perguntas.
- `compinit` é carregado no primeiro Tab (peça `zsh_opts_termux`): não mova para a abertura.
- Textos das perguntas em `.chezmoi.toml.tmpl` não podem ter vírgula nem `=`: o texto vira a chave das opções `--promptString`, `--promptBool` e `--promptChoice` (usadas em automação e CI).
- Pipelines como `tr ... </dev/urandom | head -c N` imprimem "Broken pipe" quando o SIGPIPE está ignorado (acontece no CI e dentro do bats). Redirecione o stderr do `tr` (`2>/dev/null`).
- O `.chezmoiignore` precisa listar `README.md`, `LICENSE` e `CLAUDE.md`, senão o chezmoi tenta copiá-los para `~/`.

- Pacotes de rede no Termux: `mtr` e `tcpdump` estão no `root-repo` (precisam de `pkg install root-repo`); `hydra`, `sqlmap`, `john` e `nikto` não foram achados nos repositórios do Termux (main, root, x11 e tur) pelo caminho do pacote. `openssl-tool` é subpacote do `openssl`. Confirme sempre com `straw doctor`.

## Créditos e inspirações
Ver a seção "Inspirações" do README.

## Idiomas (pt e en)

- O idioma vem da chave `lang` (pergunta no `chezmoi init`). Mensagens de execução ficam em `.chezmoidata/i18n.yaml`, sempre nos dois idiomas, e entram nos templates com `{{ template "t" (list . "chave") }}`. Se faltar a chave no idioma escolhido, a peça `.chezmoitemplates/t` usa o inglês, depois o português, e por fim mostra o nome da chave (nada quebra). Rode `python scripts/check-i18n.py` para ver o que falta.
- As perguntas da instalação ficam dentro de `.chezmoi.toml.tmpl` (o init não enxerga `.chezmoidata`).
- Texto de pergunta não pode ter vírgula nem `=` (as flags `--promptString` usam o texto como chave).
- README.md é em inglês e README.pt-BR.md em português: ao mudar um, mude o outro.

## Estado atual (2026-12-22)

- v1.9.0: o `straw` sem argumentos abre o menu em Go com abas e toque (Início, Ferr., Loja, Perfis, Scripts, Config, Backup, Mais). `internal/app` tem backup, config e catálogo; Loja, Perfis e Scripts executam pelo bash. Falta: Aplicar/Desfazer, git no Início como opção.
- v1.6.1 lançada: `straw` com menu (Tools, Perfis, Buscar, Instalar um, Store, Scripts e Configurações), `straw config` (shell, fonte, tema, prompt, idioma), `straw update` (atualiza também o `straw-ui`) e aviso diário de versão nova; parte em Go (`straw doctor`, `straw tools`); release do binário por CI (arm64 e amd64, sha256 e atestação) e `install.sh` com fallback em bash.
- Alvos: Termux, Debian/Ubuntu e Alpine (variável `.target`, que o `.chezmoi.toml.tmpl` grava; `STRAW_TARGET` força um valor nos testes). O Ubuntu foi testado à mão no proot-distro; Debian, Ubuntu e Alpine são testados no CI, em contêineres.
- Store, Scripts e Perfis têm três partes: do projeto, seus e criar. Seus: `~/.config/strawdotez/{addons,profiles}` e `~/Scripts`. Ajustes pessoais: `~/.config/strawdotez/local.sh` (carregado no bash e no zsh; nunca sobrescrito).
- Testes: 110 no bats (`~/bats-core/bin/bats tests/`). O CI roda o instalador em contêineres Debian, Ubuntu e Alpine.
- Documentação em `docs/`: ARCHITECTURE, ROADMAP, SECURITY, CONTRIBUTING, CHECKLIST, TROUBLESHOOTING (pt e en) e REVIEW. Na raiz ficam README (pt e en), LICENSE, CHANGELOG, CLAUDE.md e `install.sh`.
- Repositório público, licença MIT. Bash abre em ~15 ms e zsh em ~30 ms no celular do dono (no proot, ~0,1 s).

## Como trabalhar neste projeto

- O dono usa só o celular (Termux). Trabalhe com comandos curtos, um passo por vez, e peça a saída de cada um.
- Arquivos grandes: envie como arquivo para baixar. Colar heredocs longos no Termux quebra.
- O repo de desenvolvimento fica em `~/strawdotez`: sempre `chezmoi -S ~/strawdotez ...`. A pasta `~/.local/share/chezmoi` é a cópia instalada pelo `install.sh`.
- Mudou uma chave em `.chezmoi.toml.tmpl` ou em `.chezmoidata/`? Rode `chezmoi init -S ~/strawdotez` (senão `missingkey=error`).
- Shebang dos scripts: `#!{{ env "PREFIX" }}/bin/bash` (o Termux não tem `/usr/bin/env`). `/tmp` não é gravável: use `$HOME` ou `$TMPDIR`.
- Zsh e bash dividem os mesmos templates: mexeu em um, confira o outro (`bash -n` e `zsh -n` na saída renderizada).
- Nunca versionar tokens, chaves ou e-mails reais. Teste mudanças renderizando os templates antes de pedir ao dono para aplicar.
- Ao concluir um item, marque no `docs/ROADMAP.md` e registre no CHANGELOG.
- Antes de cada push, siga o `docs/CHECKLIST.md`.
- Preferências do dono: responda em português; mensagens curtas; um passo por vez; quando pedir "via cat", mande o heredoc no chat (e, se a colagem quebrar, o arquivo); enquetes (AskUserQuestion) quando houver escolha; nada de emoji fora dos títulos de grupo do `straw tools`; **nunca tela cheia no Termux** (`fullscreen = false` e `use-fullscreen-workaround = false` nos dois perfis de `termux.properties`; **sem beep** (`bell-character = ignore`); o `tests/properties.bats` confere).
- Restrições fixas: `allow-external-apps` fica `false`; sem crédito ao Dev Core Termux; o repositório de dotfiles do PC é um projeto separado, para depois; Ctrl+R sem remover duplicados por enquanto; a opção "Configs" no menu fica para o dono decidir.

## Onde paramos (2026-11-30)

Leia `docs/ARCHITECTURE.md` antes de mexer em pastas ou no `straw`. Decisões já tomadas:

- O `straw` vai virar um binário único em Go, com interface visual (uma coluna, itens grandes, botão de voltar sempre no mesmo lugar, prévia de tema e fonte antes de aplicar). O bash fica como plano B, congelado: só correção de bug, recurso novo entra só em Go.
- Binário se chama `straw`; como o script bash tem o mesmo nome, o binário fica em outro caminho durante a transição (`~/.local/share/strawdotez/bin/straw`) e o script bash chama esse caminho.
- Dados de temas, fontes e addons: embutidos no binário com `go:embed`, a origem continua em `.chezmoidata/`.
- `install.sh` e os scripts do chezmoi ficam em bash para sempre.

Etapa 2 feita: `cmd/straw` com a tela inicial; o bash sem argumentos, em terminal, chama o binário em `~/.local/share/strawdotez/bin/straw` se ele existir (`STRAW_BIN` troca o caminho, `STRAW_NO_BIN=1` desliga). A release publica `straw-linux-<arch>` e o `install.sh` e o `straw update` o baixam com checksum (opcional: sem ele o bash segue). Próximo passo: etapa 3, o `config` com prévia (medir o tempo contra o bash), depois Scripts e Perfis, e por fim `update` e `doctor`.

Decisão (2026-12-01): a **Store saiu dos menus** (tela inicial em Go e `straw menu`); o comando `straw store`, os addons e o `addons_off` continuam funcionando, e o código só será apagado se ninguém sentir falta. Instalar pacote pelo nome agora é do **Tools** em Go: busca no catálogo; sem resultado, Enter procura no gerenciador (`pm.Search`: `apt-cache` ou `apk`); sem resultado, Enter instala o nome digitado (só `[a-z0-9+._-]`). O item "Instalar um" do menu bash fica como plano B congelado.

Pendências menores: validar o Alpine em um aparelho de verdade; opção "Configs" no menu; o navegador `cheznav` que o dono quer usar (conferir se existe pacote no Termux).
