# strawdotez: instruções para o Claude Code

Antes de mudar algo, leia `docs/dev/GUIA-IA.md`, `docs/dev/DECISOES.md` e `docs/dev/CODIGO.md`.

## Objetivo
**Meta:** dotfiles para Termux (celular e tablet), fáceis para quem nunca usou, bonitos, confiáveis e mantíveis por anos por uma pessoa só. Gerenciados com chezmoi, instalados com um comando.

**Suporte:** o Termux é a prioridade. Debian, Ubuntu e Alpine (proot ou servidor) são secundários e continuam. PC completo é outro projeto.

**Prioridade**, nesta ordem: 1) não perder nem quebrar nada do usuário; 2) lógica e scripts testados e sem duplicação; 3) interface simples e bonita; 4) novidades.

## Princípios
1. Instalação em um comando, rápida e idempotente (rodar de novo não quebra nada).
2. Abertura do shell rápida: meta de bash abaixo de 30ms e zsh abaixo de 50ms.
3. Personalizável por pergunta na instalação (nome, e-mail, perfil celular/tablet).
4. Zero segredos no repo. Nunca fixar nome ou e-mail em arquivo versionado.
5. Bash é o shell principal; o zsh é opcional, mas deve funcionar igual.

## Estrutura
- `.chezmoi.toml.tmpl`: perguntas da instalação; define `.name`, `.email`, `.device`.
- `.chezmoidata/packages.yaml`: lista de pacotes do Termux (fonte única).
- `.chezmoiexternal.toml.tmpl`: baixa os plugins do zsh do GitHub.
- `.chezmoiscripts/`: instala pacotes (before), copia o bash.bashrc do Termux, aplica o perfil e recarrega as configurações (after).
- `.chezmoitemplates/`: peças reutilizáveis (ver abaixo).
- `dot_bashrc.tmpl` e `dot_zshrc.tmpl`: só montam as peças, em ordem.
- `private_dot_gitconfig` e `create_private_dot_gitconfig-local.tmpl`: git.
- `private_dot_termux/`: `termux.properties.cell` e `.tablet`, cores e fonte.
- `.chezmoidata/straw.yaml`: módulos (com `icon`, `group` cli/dev/net e pacotes por ambiente termux/apt/apk) e perfis (com `icon`) do comando `straw`.
- `dot_local/bin/executable_straw`: o comando `straw` em bash (menu fzf, install, doctor, tools). É a base e o plano B.
- `dot_local/share/strawdotez/`: dados gerados pelo chezmoi para o `straw`: `messages.sh`, `modules.tsv` (7 colunas), `profiles.tsv` (5 colunas) e `straw.json` (para o Go).
- `cmd/straw/` e `internal/`: parte em Go (menu, `straw doctor` e `straw tools`). Lê o `straw.json`; a meta (ver `docs/dev/ARCHITECTURE.md`) é substituí-lo por partes, com o bash como plano B.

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
- Plataforma: a detecção fica só em `.chezmoi.toml.tmpl` (variável `.target`: `termux`, `debian` ou `alpine`). Nos templates use `index . "target" | default "termux"`, porque instalações antigas não têm a chave. O que só vale no Termux (`.termux/`, fonte, tema, scripts que usam `$PREFIX` ou `termux-*`) fica atrás desse teste, e o `.chezmoiignore` cobre os arquivos. Não crie outras condicionais de plataforma.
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
- O menu principal é em Go (`cmd/straw`). O menu tem 8 abas e não envia nada ao GitHub. O bash é o plano B (`straw menu`, só pelo terminal) e ainda executa Perfis, Scripts e addons.
- Dados vêm do `straw.json`; mensagens do `.chezmoidata/i18n.yaml` (chaves `straw_*`, usadas sem o prefixo no Go).
- `internal/ui`: interface de terminal própria (modo raw via `syscall`, teclas, tela com cores e emojis). Sem dependências externas: o sandbox não alcança `proxy.golang.org` nem `golang.org/x`. `STRAW_UI_SIMPLE=1` usa o modo simples (lista e prompt).
- Antes de adicionar uma, meça o tempo de build no celular.
- Código de sistema (`dpkg`, `apk`, `PATH`) fica atrás da interface `System` para os testes usarem um falso.
- Teste: `gofmt -l .`, `go vet ./...` e `go test ./...` (o CI roda os três). Compilar no celular: `go build -o ~/.local/share/strawdotez/bin/straw ./cmd/straw`.
- Colunas dos `.tsv` são conferidas em `scripts/ci-check.sh`: mudou a quantidade, ajuste lá e no bash.

Organização (manter limpa e modular):

- Camadas: `internal/ui` chama `internal/app`, que mexe no sistema. Tela não roda comando nem grava arquivo.
- Um arquivo por assunto. Em `internal/ui`: `app.go` (estado), `app_update.go` (teclas e toques), `app_view.go` (desenho), `app_run.go` (laço), `tabs.go`, `palette.go` (temas) e um arquivo por aba ou tela (`home.go`, `files.go`, `store.go`, `profiles.go`, `config.go`, `backup.go`, `more.go`, `catalog.go`, `uninstall.go`).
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
- README.md é em inglês e README.pt-BR.md em português. A tradução de README e documentos está pausada (2027-01-01): mude só o português e deixe a pendência no ROADMAP. Mensagens do menu e do instalador continuam nos dois idiomas.

## Estado atual (2027-01-01)

- Última release: v1.13.0. A ordem do que vem está em `docs/dev/ROADMAP.md`. O protótipo em `docs/prototipo/` é a referência visual, não a lista de recursos. O straw-ui foi aposentado.
- O menu está descrito em `docs/MENU.md`; o que falta está em `docs/dev/ROADMAP.md` e `docs/dev/ROADMAP-interface.md`.
- Alvos: Termux, Debian/Ubuntu e Alpine (variável `.target`, que o `.chezmoi.toml.tmpl` grava; `STRAW_TARGET` força um valor nos testes). O Ubuntu foi testado à mão no proot-distro; o Alpine só no CI.
- Ajustes de quem usa: `~/.config/strawdotez/{addons,profiles}`, `~/Scripts` e `~/.config/strawdotez/local.sh` (nunca sobrescrito).
- Testes: `bats tests/`, `go test ./...` e `bash scripts/testar.sh`. O CI roda o instalador em contêineres Debian, Ubuntu e Alpine.
- Documentação: índice em `docs/README.md`. Na raiz ficam README (pt e en), LICENSE, CHANGELOG, CLAUDE.md e `install.sh`.
- Pendências menores: validar o Alpine em um aparelho; o navegador `cheznav` que o dono quer usar (conferir se existe pacote no Termux).

## Merge e release

Regra do dono (2027-01-01). Vale para qualquer assistente de IA.

- Pode fazer o merge sozinho, sem perguntar, quando o CI estiver verde e o PR não se encaixar em nenhuma exceção.
- **Pare e pergunte ao dono** se o PR:
  - muda algo no Termux (o teste `termux` acusou mudança ou você usou `TERMUX_ACEITO`);
  - mexe em `install.sh`, desinstalação, backup, restauração ou `.chezmoiscripts/`;
  - altera o CI ou os próprios testes para fazer passar;
  - apaga arquivos do usuário, ou você não tem certeza do risco.
- Nunca crie release sem o dono pedir.
- Para esperar o CI, não use `sleep` longo: use `gh pr checks <número> --watch`. Se o ambiente bloquear esse comando (GraphQL), use `gh run watch <id> --exit-status`.
- Depois do merge, diga ao dono em 3 linhas o que entrou no `main`.

## Como trabalhar neste projeto

- Um PR por vez. Em mudança arriscada, mostre o plano antes de alterar.
- Dotfiles novos precisam funcionar com o binário antigo (`straw update` puxa o `main`; o binário vem da última release).
- Avise o dono quando ele precisar testar no aparelho.
- Linguagem: o padrão é bash e Go, e a migração do bash para Go continua como meta. Outra linguagem só se for claramente melhor, explicando antes ao dono o motivo e o que instalar no Termux.
- Autonomia: a ordem e a solução de PRs pequenos, dentro da meta e da prioridade acima, são suas (merge e release: regra acima). Pergunte antes de mudar o rumo.
- O dono usa só o celular e o tablet (Termux). Trabalhe com comandos curtos, um passo por vez, e peça a saída de cada um.
- Arquivos grandes: envie como arquivo para baixar. Colar heredocs longos no Termux quebra.
- O repo de desenvolvimento fica em `~/strawdotez`: sempre `chezmoi -S ~/strawdotez ...`. A pasta `~/.local/share/chezmoi` é a cópia instalada pelo `install.sh`.
- Mudou uma chave em `.chezmoi.toml.tmpl` ou em `.chezmoidata/`? Rode `chezmoi init -S ~/strawdotez` (senão `missingkey=error`).
- Shebang dos scripts: `#!{{ env "PREFIX" }}/bin/bash` (o Termux não tem `/usr/bin/env`). `/tmp` não é gravável: use `$HOME` ou `$TMPDIR`.
- Zsh e bash dividem os mesmos templates: mexeu em um, confira o outro (`bash -n` e `zsh -n` na saída renderizada).
- Nunca versionar tokens, chaves ou e-mails reais. Teste mudanças renderizando os templates antes de pedir ao dono para aplicar.
- Ao concluir um item, marque no `docs/dev/ROADMAP.md` e registre no CHANGELOG.
- Antes de cada push, siga o `docs/dev/CHECKLIST.md`.
- Preferências do dono: responda em português; mensagens curtas; um passo por vez; quando pedir "via cat", mande o heredoc no chat (e, se a colagem quebrar, o arquivo); enquetes (AskUserQuestion) quando houver escolha; emojis desligados por padrão, só aparecem com a opção ligada; **nunca tela cheia no Termux** (`fullscreen = false` e `use-fullscreen-workaround = false` nos dois perfis de `termux.properties`; **sem beep** (`bell-character = ignore`); o `tests/properties.bats` confere).
- Restrições fixas: `allow-external-apps` fica `false`; sem crédito ao Dev Core Termux; o repositório de dotfiles do PC é um projeto separado, para depois; Ctrl+R sem remover duplicados por enquanto; a opção "Configs" no menu fica para o dono decidir.
