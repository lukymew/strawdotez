# Roadmap da interface (Go)

Referência visual: `interface.html`, nesta pasta. É uma simulação: comandos, arquivos e dados são ilustrativos. Onde o protótipo e o repositório divergirem, vale o repositório.

Legenda: `[x]` feito, `[ ]` planejado.

## Decisões

- Linguagem: Go, partindo de `cmd/straw` e `internal/ui`.
- A interface chama o `chezmoi` e não reimplementa `diff`, `apply` nem `update`.
- Os addons viram "Extras do shell", dentro de Config.
- Referências de ideias: chezmoi-tui e clin-rs.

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

- [ ] Toque (eventos de mouse do terminal), mantendo o teclado.
- [ ] Um painel em tela estreita (menos de 90 colunas ou 18 linhas) e dois em tela larga.
- [ ] Status e diferenças, com detalhe do arquivo.
- [ ] Backup automático e lista de backups.
- [ ] Aplicar e Desfazer.
- [ ] Modo somente leitura.

Pronto quando: no celular, dá para ver o que muda, aplicar e voltar atrás sem digitar comandos.

## Fase 2: configurações e extras

- [ ] Shell, tema, fonte, prompt, idioma e logo, com prévia.
- [ ] Extras do shell: ver as funções, ligar, desligar e criar o seu.
- [ ] Aproveitar nome e e-mail já configurados no git.
- [ ] Desinstalar, restaurando os arquivos antigos.

## Fase 3: pacotes, perfis e scripts

- [ ] Busca e instalação de pacotes (a partir do `straw tools`).
- [ ] Perfis do projeto (`.chezmoidata/straw.yaml`) e do usuário.
- [ ] Scripts do projeto e do usuário.
- [ ] `doctor` e `update` no mesmo binário.

## Fase 4: avaliar depois

- [ ] Ajuda para a chave SSH do GitHub.
- [ ] Projetos por URL, com prévia e confirmação.
- [ ] Sync seletivo de arquivos no aparelho atual.
- [ ] Gerenciados por pasta e árvore da fonte.
- [ ] Configurações de tmux, neovim e lazygit (ainda não existem no repositório).
