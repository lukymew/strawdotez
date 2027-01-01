<div align="center">

# strawdotez

**Seu Termux completo em um comando.**
Shell, pacotes, tema, fonte e atalhos, para celular e tablet. Também funciona no Debian, no Ubuntu e no Alpine (proot-distro ou nativo).

![Termux](https://img.shields.io/badge/plataforma-Termux%20%7C%20Debian%20%7C%20Ubuntu%20%7C%20Alpine-000000?logo=android&logoColor=white)
![Shell](https://img.shields.io/badge/shell-bash%20%7C%20zsh-4EAA25?logo=gnubash&logoColor=white)
![chezmoi](https://img.shields.io/badge/gerenciado%20com-chezmoi-3b82f6)

[English](README.md) · **Português**

</div>

---

## Destaques

- **Um comando** instala tudo e pode ser repetido sem quebrar nada.
- **Rápido:** o bash abre em cerca de 15ms e o zsh em cerca de 30ms (medido no celular).
- **Bash e zsh** com os mesmos aliases e funções, escritos uma vez só.
- **Perfis de tela** para celular e tablet, com troca por comando.
- **Personalizável** por perguntas na instalação: idioma, nome, e-mail, perfil, shell, logo e cabeçalho, e mensagem de boas-vindas do Termux.
- **Scripts e perfis:** rode scripts prontos ou seus e guarde seus perfis de pacotes, tudo pelo menu `straw`, com toque.
- **Backup e restauração** dos seus dotfiles pelo menu.
- **Debian, Ubuntu e Alpine** (proot-distro ou nativo) ganham os mesmos aliases, funções, prompt e zsh.
- **Sem segredos** no repositório.

## Prévia

| bash | zsh |
|------|-----|
| <img src="docs/img/bash.jpg" width="320"> | <img src="docs/img/zsh.jpg" width="320"> |

## Instalação

No Termux (de preferência o do [F-Droid](https://f-droid.org/packages/com.termux/)):

```bash
pkg install -y chezmoi git
chezmoi init --apply lukymew/strawdotez
```

Ou em uma linha:

```bash
curl -fsSL https://raw.githubusercontent.com/lukymew/strawdotez/main/install.sh | bash
```

Coloque `-s -- --defaults` depois de `bash` para pular as perguntas e usar os padrões.

Na primeira instalação, os arquivos que já existiam e seriam sobrescritos vão para `~/straw-backup/antes-da-instalacao/`. Para voltar: `bash ~/straw-backup/antes-da-instalacao/restaurar.sh`.

### Debian, Ubuntu e Alpine (proot-distro ou nativo)

No Termux, crie a distro uma vez com `proot-distro install ubuntu` e entre com `proot-distro login ubuntu`. Depois, dentro do Debian ou do Ubuntu:

```bash
apt update && apt install -y curl git ca-certificates
curl -fsSL https://raw.githubusercontent.com/lukymew/strawdotez/main/install.sh | bash
```

O instalador reconhece o sistema, instala o chezmoi pelo instalador oficial e aplica a configuração enxuta: `.bashrc` e `.zshrc` (aliases, funções, prompt colorido, fzf, zoxide e os plugins do zsh) e o `straw`. As partes só do Termux (teclas extras, cores, fonte, `.termux/`) são puladas, e as perguntas do Termux não aparecem. Rode `exec bash` no fim. Veja a [Solução de problemas](docs/TROUBLESHOOTING.pt-BR.md) se aparecer `/data/local/tmp`, cache velho ou relógio errado.

No **Alpine** (`proot-distro install alpine` e depois `proot-distro login alpine`), o sistema vem só com o BusyBox, então instale o bash antes:

```sh
apk add bash curl git ca-certificates
curl -fsSL https://raw.githubusercontent.com/lukymew/strawdotez/main/install.sh | bash
```

O instalador usa o `apk` para o chezmoi e os pacotes básicos. Os binários em Go são estáticos e funcionam no Alpine (musl) sem ajuste.

Para instalar uma versão específica em vez do `main`, acrescente `--version v1.2.0` (`... | bash -s -- --version v1.2.0`). Uma instalação fixada não muda com o `straw update`; rode o instalador de novo para trocar de versão.

Quer ler o instalador antes de rodar? Veja o [SECURITY.md](docs/SECURITY.md#conferir-o-instalador-antes-de-rodar-opcional).

Ele faz algumas perguntas (Enter aceita o padrão de cada uma):

| Pergunta | Para que serve |
|---|---|
| Idioma | `pt` ou `en` (mensagens e avisos) |
| Nome para o git | vira o `user.name` do git (opcional) |
| E-mail para o git | vira o `user.email` do git (opcional) |
| Perfil do Termux | `cell` (celular) ou `tablet` |
| Shell | `bash` ou `zsh` como shell padrão |
| Logo e cabeçalho | mostra ou não o logo ao abrir o terminal |
| Boas-vindas do Termux | desliga a mensagem padrão (`.hushlogin`) |

Depois ele instala os pacotes, baixa os plugins do zsh e aplica as configurações. Abra uma sessão nova para ver o resultado.

## O que vem

- **Pacotes:** zsh, git, neovim, micro, tmux, fzf, ripgrep, fd, bat, lazygit, eza, zoxide, gh, nodejs, python, openssh e outros (a lista completa está em `.chezmoidata/packages.yaml`).
- **bash:** logo e cabeçalho de boas-vindas, prompt próprio, histórico melhorado, aviso de pacote quando um comando não existe.
- **zsh:** sugestões a partir do histórico, destaque de sintaxe, autocompletar e o mesmo prompt do bash.
- **Ferramentas:** `Ctrl+R` busca no histórico com fzf e `z pasta` pula para a pasta mais usada.
- **Funções úteis:** `extract`, `genpasswd`, `his`, `xtop`, `mkcd`, utilitários de rede e de arquivos.
- **Termux:** teclas extras, cores, fonte e dois perfis de interface.

## O menu

`straw` abre um menu por toque com oito abas:

| Aba | Para quê |
|---|---|
| Início | atualizar, ver o que muda, aplicar e desfazer |
| Status | ver e aplicar só o que você marcar |
| Ger. | arquivos gerenciados, e adicionar um seu |
| Scripts | rodar e criar scripts |
| Loja | pacotes e perfis de pacotes |
| Config | shell, tema, fonte, prompt, idioma e extras |
| Backup | criar, ver e restaurar cópias |
| Mais | diagnóstico, ajuda e desinstalar |

O menu não envia nada ao GitHub. O que há em cada aba está no [guia do menu](docs/MENU.md), e a organização do código, na [arquitetura](docs/dev/ARCHITECTURE.md).

## Uso no dia a dia

| Comando | O que faz |
|---|---|
| `chezmoi update` | baixa e aplica as novidades do repositório |
| `chezmoi diff` | mostra o que vai mudar antes de aplicar |
| `termux-modo-tablet` | ativa o perfil de tablet |
| `termux-modo-celular` | ativa o perfil de celular |
| `crb` | restaura o `bash.bashrc` do Termux se ele for corrompido |
| `straw` | menu por toque (Go): início, status, gerenciados, scripts, loja, config, backup e mais ([guia](docs/MENU.md)) |
| `straw menu` | o menu de texto anterior (fzf), mantido como plano B |
| `straw profiles` | perfis de pacotes: do projeto, seus e criar |
| `straw store` | addons do shell: ligar e desligar, seus e criar |
| `straw scripts` | scripts prontos, seus (`~/Scripts`) e criar |
| `straw config` | muda shell, fonte, tema, prompt, idioma e mais |
| `straw install` | instala pacotes pelo nome |
| `straw tools [busca]` | navegador interativo: busca ao vivo, marca várias e instala (Go); com um termo, só lista os resultados |
| `straw doctor` | diagnostica o ambiente e as listas de pacotes (Go) |
| `straw update` | baixa e aplica as novidades |

`straw tools` e `straw doctor` rodam no binário `straw`, em Go, que o `install.sh` baixa da última release (com conferência de sha256). Se o download falhar, o resto segue funcionando em bash. Para compilar você mesmo:

```sh
pkg install golang
go build -o ~/.local/share/strawdotez/bin/straw ./cmd/straw
```

`STRAW_PLAIN=1` desliga os emojis do menu.

## Extras do shell, scripts e perfis

Os três têm as mesmas três partes: as do projeto, as **suas** e **criar**. No menu, os extras do shell ficam na Config e os perfis na aba Loja, que também instala pacotes.

| | Projeto | Seus | Criar |
|---|---|---|---|
| **Extras do shell** (`straw store`) | addons `utils`, `net` e `ai` (funções do shell) | `~/.config/strawdotez/addons/NOME.sh`, carregados pelo bash e pelo zsh | `straw store new NOME` |
| **Scripts** (`straw scripts`) | `sysinfo`, `ports`, `cleanup`, `backup-config` | arquivos em `~/Scripts` (`.sh`, `.py` ou executável) | `straw scripts new NOME` |
| **Perfis** (`straw profiles`) | mínimo, padrão, desenvolvedor e outros | `~/.config/strawdotez/profiles/NOME.txt`: um pacote por linha, `@modulo` inclui um módulo do projeto | `straw profiles new NOME` |

Desligar um addon seu renomeia o arquivo para `NOME.sh.off`. Desligar um addon do projeto fica gravado em `addons_off` no `chezmoi.toml`. Os seus scripts têm prioridade sobre os do projeto com o mesmo nome.

## Estrutura

```text
.chezmoi.toml.tmpl          perguntas da instalação
.chezmoidata/packages.yaml  lista de pacotes
.chezmoidata/i18n.yaml      mensagens em português e inglês
.chezmoidata/straw.yaml     módulos e perfis do `straw menu`
.chezmoidata/addons.yaml    addons do `straw store`
.chezmoiexternal.toml.tmpl  plugins do zsh, fontes e temas baixados do GitHub (fixados)
cmd/ e internal/            parte em Go do `straw` (menu, backup, tools, doctor)
.chezmoiscripts/            instala pacotes, bash.bashrc e recarrega o Termux
.chezmoitemplates/          peças reutilizáveis (aliases, funções, opções)
dot_bashrc.tmpl             monta o ~/.bashrc (Termux, Debian, Ubuntu ou Alpine)
dot_local/share/strawdotez/ dados do `straw` e os scripts prontos
dot_zshrc.tmpl              monta o ~/.zshrc
private_dot_termux/         propriedades, cores e fonte do Termux
docs/                       documentação (comece por docs/README.md)
```

## Personalizando

- **Adicionar um pacote:** coloque o nome em `.chezmoidata/packages.yaml` e rode `chezmoi apply`.
- **Adicionar um alias:** edite `.chezmoitemplates/aliases_termux`.
- **Adicionar uma função:** use o arquivo do assunto em `.chezmoitemplates/functions_*_termux`.
- **Adicionar uma mensagem:** coloque em `.chezmoidata/i18n.yaml`, em `pt` e em `en`.
- **Trocar o título do cabeçalho:** edite `banner_title` em `.chezmoidata/ui.yaml` e rode `chezmoi init` e `chezmoi apply`.
- **Trocar shell, fonte, tema de cores, prompt, idioma e mais:** rode `straw config` (menu) ou `straw config set theme dracula`.
- **Escolher o logo do zsh:** `straw config set logo straw` (também `obscure`, `termux`, `minimal` e `none`). Com `straw config set logo custom` você ganha o arquivo `~/.config/strawdotez/logo.txt` para colar qualquer arte ASCII. O logo aparece ao abrir o zsh (arco-íris com `lolcat`, azul sem ele) e segue a opção "banner". Dá para ter vários logos seus em `~/.config/strawdotez/logos/`: Config, Logo, Novo logo.
- **Trocar as cores ou a fonte:** edite os arquivos em `private_dot_termux/`.
- **Ajustes pessoais que precisam sobreviver às atualizações** (seu `PATH`, aliases, `TZ`): coloque em `~/.config/strawdotez/local.sh`. O bash e o zsh carregam esse arquivo e o projeto nunca o sobrescreve.

Veja [Solução de problemas](docs/TROUBLESHOOTING.pt-BR.md) e [Contribuindo](docs/CONTRIBUTING.md).

## Créditos e inspirações

Este projeto não existiria sem o trabalho de outras pessoas:

- [**Dragon Bash**](https://github.com/SnowPerfectDev/Dragon-Bash) (SnowPerfectDev): base do bashrc do Termux.
- [**Gogh**](https://github.com/Mayccoll/Gogh): o tema de cores Argonaut.
- [**chezmoi**](https://www.chezmoi.io/): gerenciamento dos dotfiles.
- [**fzf**](https://github.com/junegunn/fzf) e [**zoxide**](https://github.com/ajeetdsouza/zoxide): busca e navegação.
- [**eza**](https://github.com/eza-community/eza): substituto moderno do `ls`.
- [**zsh-autosuggestions**](https://github.com/zsh-users/zsh-autosuggestions) e [**zsh-syntax-highlighting**](https://github.com/zsh-users/zsh-syntax-highlighting): plugins do zsh.
- [**Termux**](https://termux.dev/) e o [**GitHub CLI**](https://cli.github.com/).

## Licença

Distribuído sob a licença [MIT](LICENSE).
