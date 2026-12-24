# Roadmap da interface (Go)

Referência visual: [`interface.html`](../prototipo/interface.html). É uma simulação: comandos, arquivos e dados são ilustrativos. Onde o protótipo e o repositório divergirem, vale o repositório.

Legenda: `[x]` feito, `[ ]` planejado.

## Decisões

- Linguagem: Go, partindo de `cmd/straw` e `internal/ui`.
- A interface chama o `chezmoi` e não reimplementa `diff`, `apply` nem `update`.
- Os addons viram "Extras do shell", dentro de Config.
- Referências de ideias: chezmoi-tui e clin-rs.
- São 8 abas (decisão do dono): o Sync virou a marcação dentro do Status e Ferramentas fica dentro de Mais.

## Termux e plataformas

- O foco é o Termux no celular e no tablet. Debian, Ubuntu e Alpine são extras; dotfiles completos de PC são outro projeto.
- Divulgar o uso em PC só depois que backup e Desfazer estiverem prontos.
- Nunca tela cheia e sem beep.
- Emojis desligados por padrão, com opção de ligar.

## Regras que valem em todas as fases

- [ ] Usar só comandos, extras e perfis que existem no repositório.
- [ ] Criar backup antes de qualquer ação que aplique mudanças.
- [ ] Pedir confirmação para aplicar, restaurar e apagar backup.
- [ ] No modo somente leitura, bloquear no código toda escrita, inclusive Config.
- [ ] Redesenhar só quando algo muda, sem loop nem animação.
- [ ] Não rodar `chezmoi status` em intervalos; guardar o resultado até o usuário pedir.
- [ ] Não abrir processos desnecessários na inicialização.
- [ ] Medir no celular antes de otimizar.
- [ ] Sem beep e sem tela cheia no Termux.

## Fase 1: ver e aplicar com segurança

- [x] Toque (eventos de mouse do terminal), mantendo o teclado.
- [x] Um painel em tela estreita (menos de 90 colunas ou 18 linhas) e dois em tela larga.
- [x] Status e diferenças, com detalhe do arquivo.
- [x] Aba Backup: backup automático e lista de backups.
- [x] Aplicar e Desfazer.
- [ ] Modo somente leitura.

Pronto quando: no celular, dá para ver o que muda, aplicar e voltar atrás sem digitar comandos.

## Fase 2: configurações e extras

- [x] Shell, tema, fonte, prompt, idioma e logo, com prévia.
- [ ] Mesma escolha de logo para bash (`bash.bashrc` do Termux e `.bashrc`) e zsh, incluindo `none` e `custom`.
- [ ] O shell lê a logo escolhida ao abrir, sem reescrever o `bash.bashrc` a cada troca.
- [x] Opção para ligar e desligar emojis.
- [x] Extras do shell: ver as funções, ligar, desligar e criar o seu.
- [ ] Aproveitar nome e e-mail já configurados no git.
- [x] Desinstalar, mantendo as configurações (os arquivos de antes da instalação não são guardados).

## Fase 3: pacotes, perfis e scripts

- [x] Busca e instalação de pacotes (a partir do `straw tools`).
- [x] Perfis do projeto (`.chezmoidata/straw.yaml`) e do usuário.
- [x] Scripts do projeto e do usuário.
- [ ] `doctor` e `update` no mesmo binário.

## Fase 4: avaliar depois

- [x] Ajuda para a chave SSH do GitHub.
- [x] Projetos por URL, com prévia e confirmação.
- [x] Aplicar só os arquivos marcados, dentro do Status.
- [x] Perguntar no menu antes de sobrescrever um arquivo mudado.
- [x] Gerenciados por pasta e árvore da fonte.
- [ ] Configurações de tmux, neovim e lazygit (ainda não existem no repositório).

## Próximos passos (pedidos pelo dono em 2026-12-24)

Na ordem combinada:

- [x] "Guardar no meu GitHub": conferir o login (guiando, sem guardar senha), criar um repositório privado da pessoa, apontar o Enviar para ele e manter o projeto como fonte das atualizações. Fork de projeto público é sempre público, por isso o repositório novo.
- [ ] Busca nas listas.
- [ ] Atualizar e o Aplicar com script rodando dentro do menu.
- [ ] Modo somente leitura, para servidor.
- [ ] Manutenção: passar mais do bash para o Go, um arquivo por tela, sem código repetido.
