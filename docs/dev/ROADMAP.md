# Roadmap

Legenda: `[x]` feito, `[ ]` planejado. As fases estão em ordem de prioridade, e dentro de cada uma os itens também.

## Ordem atual

Atualizada em 2027-01-01, pela prioridade do `CLAUDE.md`.

Feito:
- [x] Teste no CI: a saída do Termux antes e depois (#19)
- [x] Comando certo de instalar na Loja do Linux (#20)
- [x] Regra de merge e release para assistentes (#21)
- [x] Backup dos arquivos existentes antes da primeira instalação (#22)
- [x] Tema e fonte sem internet não apagam o que estava; teste no `termux-docker` (#23). A parte em Go depende de release
- [x] Importar backup aceita só os arquivos que um backup deve ter (#26). Depende de release
- [x] Aviso certo no instalador quando um download falha (#28)
- [x] Importação testada pelo dono no tablet (2027-01-01): ida e volta aceita, arquivo de fora ignorado; restaurar a cópia importada também, numa HOME separada no tablet

A fazer:
1. [x] Backup antes de mudar uma opção também no `straw` em bash
2. [x] Backup e exportação com os arquivos do usuário (`~/.config/strawdotez`, `~/Scripts`). A parte em Go depende de release
3. [x] Não perder edições no `bash.bashrc` e no `termux.properties`. Já feito: cópia e pergunta antes de gravar por cima; nome com `#` no git; mudar nome e e-mail no `straw config`; desinstalação que o `chezmoi apply` desfazia (depende de release)
4. [x] Falha de pacote não pode passar como sucesso
5. [x] Rodar o instalador de novo atualizar ou trocar de versão
6. [ ] Tirar do Linux o que é só do Termux
7. [ ] Juntar os dados dos gerenciadores de pacote
8. [ ] Separar o script de pacotes, com o Termux igual
9. [ ] Renomear os `*_termux` que valem nos dois (antes, testar se o chezmoi roda de novo um script renomeado)

Já feito fora da lista: `chsh` sem root não trava; o `straw` lê o sistema detectado pelo chezmoi (a parte em Go depende de release).

Pendência: traduzir para o inglês o README e os documentos mudados desde 2027-01-01 (pausado para economizar).

A decidir: a importação aceitar `~/Scripts` e `~/.config/strawdotez` (hoje ficam de fora; são código que o shell roda).

A decidir: ao importar em outro aparelho, os arquivos incluídos com "Adicionar arquivo" ficam de fora, porque o chezmoi de lá não os gerencia.

Depois (interface): Atualizar e Aplicar com script dentro do menu; modo somente leitura.

## Fase 0: base (concluída)
- [x] Repo só Termux, gerenciado com chezmoi
- [x] Instalação em um comando e idempotente
- [x] Perguntas na instalação: nome, e-mail (opcionais) e perfil celular/tablet
- [x] Opções na instalação: logo e cabeçalho, e mensagem de boas-vindas do Termux (`.hushlogin`)
- [x] Pacotes em um arquivo de dados (`.chezmoidata/packages.yaml`)
- [x] Plugins do zsh baixados do GitHub (`.chezmoiexternal.toml`)
- [x] Código comum a bash e zsh, dividido por assunto
- [x] Desempenho: bash ~15ms e zsh ~30ms de abertura
- [x] fzf e zoxide com cache; autocompletar do zsh carregado no primeiro Tab
- [x] README, `CLAUDE.md`, licença MIT e créditos

## Fase 1: lançamento
- [x] Descrição e tópicos no GitHub (`termux`, `dotfiles`, `chezmoi`, `bash`, `zsh`)
- [x] Teste de instalação limpa como estranho (repo público, sem login)
- [x] Prints no README (bash e zsh)
- [x] Português e inglês: idioma escolhido na instalação, mensagens em `.chezmoidata/i18n.yaml`, README nos dois idiomas
- [x] Primeira versão marcada (`v1.0.0`) e `CHANGELOG.md`
- [x] Script de instalação em uma linha (instala `chezmoi` e `git` e já roda o `init`)
- [x] Aviso de pacotes que falharam no final da instalação

## Fase 2: qualidade e automação
- [x] CI no GitHub: renderizar todos os templates em cada push
- [x] CI: `bash -n`, `zsh -n` e `shellcheck` nos scripts e nas peças
- [x] CI: teste de instalação em um contêiner do Termux
- [x] Script de medição de abertura no repo (`scripts/bench.sh`) com orçamento de tempo
- [x] Verificação de segredos antes de cada commit (gitleaks ou semelhante)
- [x] Testes do comando `straw` com bats (`tests/straw.bats`)
- [x] Testes para as funções utilitárias do shell mais usadas

## Fase 3: personalização
- [x] Comando `straw` com `straw menu`: ferramentas por módulo e perfis (mínimo, padrão e completo)
- [x] Módulos opcionais: IA local, rede e segurança, utilitários (addons, ligados e desligados em `straw store`)
- [x] Perfis de instalação: mínimo, padrão e completo (`straw menu`)
- [x] Escolha de tema de cores e de fonte (`straw config`)
- [ ] Mais perfis de tela, como celular com teclado físico
- [x] Escolha do shell padrão (bash ou zsh) por pergunta
- [x] Opção de prompt: o atual ou o Starship (`straw config set prompt starship`)

## Fase 4: ambiente completo
- [ ] Configuração do tmux
- [ ] Configuração do neovim
- [ ] Configuração do lazygit e extras do git (aliases, ignore global)
- [ ] ~~Ajuda para chaves SSH no menu~~ (removida em 2026-12-24, junto com as ferramentas do GitHub)
- [ ] Integração com Termux:API (bateria, notificações, área de transferência)
- [ ] Scripts de inicialização com Termux:Boot e atalhos com Termux:Widget
- [ ] Configuração do Termux:Styling

## Fase 5: desempenho
- [ ] Carregar o syntax-highlighting depois do primeiro prompt (zsh-defer)
- [ ] Compilar o `.zshrc` (`zcompile`) se o ganho compensar
- [ ] Revisar o cabeçalho do bash: logo e cálculo de largura
- [ ] Meta fixa: bash abaixo de 30ms e zsh abaixo de 50ms, verificada no CI

## Fase 6: segurança e privacidade
- [x] Política escrita de segredos (nunca no repo): `SECURITY.md`
- [ ] Criptografia de arquivos sensíveis com `age`, se algum dia houver
- [x] Revisar aliases perigosos (`rmrf` e `iptablesflush` removidos; os demais documentados)
- [x] Revisar o `allow-external-apps` do `termux.properties` e documentar o risco
- [x] Verificação de integridade do script de instalação em uma linha (`install.sh` e sha256 na release)

## Fase 7: experiência de uso
- [x] Reavaliação do código (`docs/dev/REVIEW.md`); correções dos achados em andamento
- [x] Comando `straw` com subcomandos `update`, `doctor`, `profiles`, `config`, `store` e `scripts` (o `bench` continua em `scripts/bench.sh`)
- [x] `straw doctor` em Go: ambiente, ferramentas, PATH e pacotes que não existem (faltam plugins, identidade do git e permissões)
- [x] `straw tools`: lista com busca, agrupada, em Go
- [x] Emojis no menu (`STRAW_PLAIN=1` desliga)
- [x] Release do binário `straw-ui` por CI (arm64 e x86_64) e `install.sh` baixando e conferindo o sha256 (sem rede, segue só com bash)
- [x] Instalar pelo navegador em Go (`straw tools`: busca ao vivo, marcar várias, instalar; interface própria sem dependências)
- [ ] Seção "Ferramentas específicas" com descrição por ferramenta
- [x] Desinstalação pelo menu, mantendo as configurações
- [x] Volta ao estado anterior à instalação (guardar os arquivos substituídos)
- [ ] Mensagem final da instalação dizendo o que foi instalado e o que fazer depois
- [x] Mensagens e documentação em português e inglês

## Fase 8: documentação e comunidade
- [x] Seção "Solução de problemas" (`docs/TROUBLESHOOTING.md`)
- [x] Guia "Como personalizar" (seção do README)
- [x] `CONTRIBUTING.md` e modelos de issue e de pull request
- [x] README em inglês
- [ ] Wiki ou site com a lista de aliases e funções
- [ ] Agradecimentos e links atualizados para as fontes de cada trecho

## Fase 9: menu interativo e addons
- [x] Menu interativo no terminal (`strawdotez menu`), com fzf ou gum
- [x] Catálogo de ferramentas por categoria (dev, rede, mídia, IA local, segurança), com instalação em um toque
- [ ] Mostrar o que já está instalado e permitir remover
- [x] Addons: módulos do projeto que podem ser ligados e desligados depois da instalação (`straw store`, com addons seus e criar)
- [ ] Lista de ferramentas escolhidas guardada em um arquivo local, aplicada pelo `chezmoi apply`
- [x] Descrição curta de cada ferramenta e dos aliases que ela traz
- [x] Documentar como criar um addon novo (README e comentário em `.chezmoidata/addons.yaml`)

## Fase 10: suporte a proot-distro (Debian, Ubuntu e Alpine)
- [x] Detectar o ambiente em `.chezmoi.toml.tmpl` e criar a variável `.target`
- [x] Trocar a trava "só Termux" por uma checagem dos alvos suportados
- [x] Pacotes por alvo no `packages.yaml` (pkg e apt)
- [x] Pacotes do Alpine (apk) no `packages.yaml`
- [x] Instalação dos pacotes com `apt-get` e `apk`, sem `sudo` quando já é root
- [x] Guardas nos trechos que dependem do Termux (`$PREFIX`, `termux-*`, `.termux/`)
- [x] Alpine: instalar bash, git e curl primeiro (feito no `install.sh`); diferenças do BusyBox ainda a validar em uso real
- [x] Linha de instalação para Debian e Ubuntu (o chezmoi usa o instalador oficial)
- [x] Testes no CI com contêineres Debian, Ubuntu e Alpine (job `containers`); falta validar em `proot-distro` de verdade
- [x] Documentar no README e na solução de problemas (Debian e Ubuntu)

## Fase 11: bash enxuto (shell principal em todos os alvos)
- [x] Abertura sem processos extras para fzf e zoxide
- [ ] Zero processos (`$(...)`) em toda a abertura do bash
- [ ] Carregar sob demanda as funções raras (IA local, rede), mantendo só stubs na abertura
- [ ] Opção de instalação para desligar o logo e o cabeçalho (modo silencioso)
- [ ] Um único arquivo de configuração em vez de `/etc/bash.bashrc` mais `~/.bashrc`
- [ ] Meta: abertura a no máximo 1,5 vez o piso do bash (hoje 18ms contra 9ms)
- [ ] Mesma configuração de bash no Debian, Ubuntu e Alpine (Fase 10)

## Ideias futuras
- [x] Perfil com `proot-distro` para quem precisa de Linux completo (Debian e Ubuntu)
- [ ] Configuração pronta para usar o Claude Code no Termux
- [ ] Sincronização entre vários dispositivos
- [ ] Backup e restauração dos dados do Termux
- [ ] Notificações de fim de comando longo
- [ ] Migrar o `straw` (bash) para Go, por partes (`straw config` primeiro), para rodar também no Alpine sem bash
  - [x] Tela inicial e Tools em Go; "Versão e ajuda" (v1.7.0 e v1.8.0)
  - [x] `config` com prévia do tema (falta a da fonte)
  - [ ] Scripts e Perfis executando em Go (as telas já são em Go)
  - [x] `doctor` e `tools` no binário `straw`; `straw-ui` aposentado
  - [ ] `update` como subcomando do binário `straw`
  - [x] Etapa 2 (esqueleto): `cmd/straw` com a tela inicial; telas ainda em bash são chamadas pelo binário (release, instalação e `straw update` do binário `straw` feitos)
- [x] Teste do instalador em contêineres Debian e Ubuntu no CI
