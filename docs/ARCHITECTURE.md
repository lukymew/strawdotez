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
│   ├── ui/                         # telas, toque, teclado e navegação
│   ├── app/                        # ações: aplicar, backup, extras, config, perfis
│   └── system/                     # chezmoi, pacotes e arquivos (usa o proc)
├── scripts/                        # só para quem desenvolve (checagens, bench)
├── tests/                          # bats do fallback em bash
├── dot_* private_dot_* ...         # arquivos do chezmoi, na raiz
├── .chezmoi*  .chezmoidata/ ...    # idem
└── .github/workflows/
```

### Camadas

`ui` chama `app`, e só `app` chama `system`. A tela nunca roda um comando nem escreve um arquivo direto.

Regras:

- **Uma porta para escrever.** Toda mudança passa por uma função de `app` que checa o modo somente leitura, exige a confirmação e cria o backup.
- **A interface não reimplementa o chezmoi.** Ela chama `diff`, `apply` e `update`.
- **Programas rodam só pelo `proc`,** que evita o `faccessat2`, bloqueado em alguns Androids.
- **Sem dependências externas.**
- **Testes com um sistema falso,** sem tocar no aparelho.
- **Sem loop de atualização:** redesenhar só quando algo muda.

Os pacotes atuais (`pm`, `proc`, `data`, `doctor`, `tools`, `cli`) continuam onde estão. `app` e `system` nascem junto com o backup, e o resto migra aos poucos.

### Dados do `straw`

A fonte é única: `.chezmoidata/`. O chezmoi gera o `straw.json`, e o Go lê esse arquivo. Não usamos `go:embed` para os YAML, porque a biblioteca padrão do Go não lê YAML.

O `straw.json` leva um número de versão do formato. Se o binário encontrar uma versão que não entende, avisa e pede para atualizar, em vez de ler errado.

### O fallback em bash

`dot_local/bin/executable_straw` continua existindo, com esta regra:

1. se o binário `straw` em Go existir, o script chama o binário;
2. se não existir (download falhou, sistema sem binário), o bash faz o trabalho;
3. o bash não ganha recurso novo. Recurso novo entra só em Go.

### Interface (UI)

- Uma coluna só, itens grandes, fáceis de tocar.
- Telas e fases em `docs/prototipo/ROADMAP-interface.md`. Os addons aparecem como "Extras do shell", dentro de Config.
- Toque e teclado. Um painel em tela estreita, dois em tela larga.
- O botão de voltar fica sempre no mesmo lugar.
- Prévia antes de aplicar: tema e fonte no `config`, e "o que vai mudar" (`chezmoi diff`) em linguagem simples.
- Cores e ícones seguem o tema escolhido; emojis desligados por padrão, com opção de ligar.

## Ordem da migração

Cada etapa só termina com os testes verdes e uma release.

As etapas 1 e 2 estão feitas. Para o que vem depois, a prioridade é a das fases em `docs/prototipo/ROADMAP-interface.md` (primeiro toque, aplicar e backup); os itens 3 a 6 abaixo seguem valendo como lista do que migrar.

1. **Este documento** e a reorganização da documentação em `docs/`.
2. **Esqueleto** `cmd/straw` com a tela inicial e o mesmo menu de hoje. O bash chama o binário se ele existir.
3. **`config`** com prévia de tema e fonte. Medir o tempo contra o bash, com o mesmo teste nos dois.
4. **Extras, Scripts e Perfis**, um por vez, cada um com Meus e Criar.
5. **`update` e `doctor`** passam a ser subcomandos do mesmo binário; o `straw-ui` é aposentado.
6. **Alpine**: com o binário único, o bash deixa de ser requisito.

## O que não muda

- `install.sh` e os scripts do chezmoi continuam em bash.
- Segredos nunca entram no repositório.
- `allow-external-apps` continua `false`.
- Releases com sha256 e atestação de proveniência.

## Decisões (2026-11-30)

- **Documentação em `docs/`:** ROADMAP, SECURITY, CONTRIBUTING e CHECKLIST saem da raiz. A raiz fica com README (pt e en), LICENSE, CHANGELOG e `install.sh`. Ao mover, atualizar os links nos README e no CLAUDE.md, e conferir se algum script de CI aponta para esses arquivos.
- **Dados lidos do `straw.json`** (revisto em 2026-12-22): substitui a ideia de embutir os dados com `go:embed`. A origem continua sendo `.chezmoidata/`.
- **Nome do binário: `straw`.** O binário em Go passa a se chamar `straw` desde o começo (o asset da release vira `straw-linux-<arch>`). Como o script bash também se chama `straw`, o ponto de instalação do binário precisa ser outro durante a transição (por exemplo `~/.local/share/strawdotez/bin/straw`), e o script bash chama esse caminho. Isso se resolve na etapa 2.
