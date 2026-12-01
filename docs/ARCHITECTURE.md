# Arquitetura

Este documento descreve como o strawdotez está organizado hoje e como ele deve ficar quando o `straw` for todo em Go. É uma **proposta**: nada aqui foi movido ainda. A ideia é mudar um pedaço por vez, com os testes verdes entre cada passo.

## Princípios

1. **O chezmoi manda nos nomes da raiz.** Arquivos como `dot_*`, `private_dot_*`, `.chezmoiscripts/`, `.chezmoidata/`, `.chezmoitemplates/` e `.chezmoiexternal.toml.tmpl` precisam ficar onde estão.
2. **O que não é do chezmoi organizamos como quisermos.** Código em Go, scripts do desenvolvedor, testes e documentação.
3. **Instalação fica em bash para sempre.** `install.sh` e os scripts do chezmoi rodam antes de qualquer coisa estar instalada.
4. **O `straw` vira um binário único em Go.** O bash fica congelado como plano B: só correção de bug, sem recurso novo.
5. **Quem usa não precisa saber de chezmoi.** O `straw` é a porta de entrada.

## Hoje

| Parte | Onde fica | Linguagem |
|-------|-----------|-----------|
| Instalador | `install.sh` | bash |
| Configuração do chezmoi | `.chezmoi.toml.tmpl`, `.chezmoidata/`, `.chezmoitemplates/`, `.chezmoiscripts/` | templates e bash |
| Comando `straw` (menu, config, store, scripts, perfis, update) | `dot_local/bin/executable_straw` | bash |
| `straw doctor` e `straw tools` | `cmd/` e `internal/` | Go |
| Scripts do projeto para o usuário | `dot_local/share/strawdotez/scripts/` | bash |
| Testes | `tests/*.bats` (110) e testes Go | bats e Go |
| CI e release | `.github/workflows/` | YAML |

Problemas que queremos resolver:

- a raiz tem muitos arquivos soltos de documentação;
- os dados do `straw` (temas, fontes, addons) ficam misturados com os dados do chezmoi em `.chezmoidata/`;
- o `straw` em bash mora longe do Go, e o menu depende de vários processos (`fzf`, `awk`, `grep`), o que pesa no proot.

## Proposta

```
strawdotez/
├── README.md  README.pt-BR.md  LICENSE  CHANGELOG.md
├── install.sh                      # fica na raiz (é a URL pública)
├── docs/                           # toda a documentação
│   ├── ARCHITECTURE.md
│   ├── ROADMAP.md  SECURITY.md  CONTRIBUTING.md  CHECKLIST.md
│   └── TROUBLESHOOTING*.md
├── cmd/
│   └── straw/                      # binário único (substitui o straw-ui)
├── internal/
│   ├── config/                     # shell, fonte, tema, prompt, idioma
│   ├── store/                      # catálogo de addons (projeto, meus, criar)
│   ├── profiles/                   # perfis (projeto, meus, criar)
│   ├── scripts/                    # scripts (projeto, meus, criar)
│   ├── tools/                      # busca e instalação de ferramentas
│   ├── doctor/                     # diagnóstico
│   ├── update/                     # atualização e aviso de versão
│   ├── ui/                         # telas, tema visual, navegação
│   └── proc/                       # execução de processos (já existe)
├── scripts/                        # só para quem desenvolve (checagens, bench)
├── tests/                          # bats do fallback em bash
├── dot_* private_dot_* ...         # arquivos do chezmoi, na raiz
├── .chezmoi*  .chezmoidata/ ...    # idem
└── .github/workflows/
```

### Dados do `straw`

Hoje: `fonts.yaml`, `themes.yaml`, `addons.yaml` e `i18n.yaml` ficam em `.chezmoidata/` porque os templates também usam. Eles continuam lá enquanto os templates precisarem. Quando o Go ler os mesmos arquivos (por exemplo, embutidos no binário com `go:embed`), existe uma única fonte de verdade.

### O fallback em bash

`dot_local/bin/executable_straw` continua existindo, com esta regra:

1. se o binário `straw` em Go existir, o script chama o binário;
2. se não existir (download falhou, sistema sem binário), o bash faz o trabalho;
3. o bash não ganha recurso novo. Recurso novo entra só em Go.

### Interface (UI)

- Uma coluna só, itens grandes, fáceis de tocar.
- Tela inicial com os itens do menu atual: Tools, Perfis, Store, Scripts, Configurações.
- O botão de voltar fica sempre no mesmo lugar.
- Prévia antes de aplicar: tema e fonte no `config`, e "o que vai mudar" (`chezmoi diff`) em linguagem simples.
- Cores e ícones seguem o tema escolhido; emoji só nos títulos de grupo, como hoje.

## Ordem da migração

Cada etapa só termina com os testes verdes e uma release.

1. **Este documento** e a reorganização da documentação em `docs/`.
2. **Esqueleto** `cmd/straw` com a tela inicial e o mesmo menu de hoje. O bash chama o binário se ele existir.
3. **`config`** com prévia de tema e fonte. Medir o tempo contra o bash, com o mesmo teste nos dois.
4. **Store, Scripts e Perfis**, um por vez, cada um com Meus e Criar.
5. **`update` e `doctor`** passam a ser subcomandos do mesmo binário; o `straw-ui` é aposentado.
6. **Alpine**: com o binário único, o bash deixa de ser requisito.

## O que não muda

- `install.sh` e os scripts do chezmoi continuam em bash.
- Segredos nunca entram no repositório.
- `allow-external-apps` continua `false`.
- Releases com sha256 e atestação de proveniência.

## Decisões (2026-11-30)

- **Documentação em `docs/`:** ROADMAP, SECURITY, CONTRIBUTING e CHECKLIST saem da raiz. A raiz fica com README (pt e en), LICENSE, CHANGELOG e `install.sh`. Ao mover, atualizar os links nos README e no CLAUDE.md, e conferir se algum script de CI aponta para esses arquivos.
- **Dados embutidos no binário:** os dados de temas, fontes e addons entram com `go:embed`, então o `straw` funciona sozinho, sem depender do chezmoi. A origem continua sendo `.chezmoidata/`, para existir uma única fonte de verdade.
- **Nome do binário: `straw`.** O binário em Go passa a se chamar `straw` desde o começo (o asset da release vira `straw-linux-<arch>`). Como o script bash também se chama `straw`, o ponto de instalação do binário precisa ser outro durante a transição (por exemplo `~/.local/share/strawdotez/bin/straw`), e o script bash chama esse caminho. Isso se resolve na etapa 2.
