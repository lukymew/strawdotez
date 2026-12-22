# Arquitetura

Como o strawdotez está organizado. O `straw` está passando do bash para o Go; cada passo só entra com os testes verdes.

## Princípios

1. **O chezmoi manda nos nomes da raiz.** Arquivos como `dot_*`, `private_dot_*`, `.chezmoiscripts/`, `.chezmoidata/`, `.chezmoitemplates/` e `.chezmoiexternal.toml.tmpl` precisam ficar onde estão.
2. **O que não é do chezmoi organizamos como quisermos.** Código em Go, scripts do desenvolvedor, testes e documentação.
3. **Instalação fica em bash para sempre.** `install.sh` e os scripts do chezmoi rodam antes de qualquer coisa estar instalada.
4. **O `straw` vira um binário único em Go.** O bash fica congelado como plano B: só correção de bug, sem recurso novo.
5. **Quem usa não precisa saber de chezmoi.** O `straw` é a porta de entrada.

## Estrutura

| Parte | Onde fica | Linguagem |
|-------|-----------|-----------|
| Instalador | `install.sh` | bash |
| Configuração do chezmoi | `.chezmoi*`, `dot_*`, `private_dot_*` | templates e bash |
| Menu `straw` | `cmd/straw`, `internal/ui`, `internal/app`, `internal/cli` | Go |
| `straw doctor` e `straw tools` | `cmd/straw-ui`, `internal/{doctor,tools,pm,data}` | Go |
| Plano B e o que ainda não foi portado | `dot_local/bin/executable_straw` | bash |
| Scripts para quem usa | `dot_local/share/strawdotez/scripts/` | bash |
| Ferramentas de desenvolvimento | `scripts/` | bash e Python |
| Testes | `tests/*.bats` e `*_test.go` | bats e Go |
| Documentação | `docs/` (índice em `docs/README.md`) | Markdown |
| CI e release | `.github/workflows/` | YAML |

### Camadas

`ui` chama `app`, e só `app` mexe no sistema. A tela nunca roda um comando nem escreve um arquivo direto; `cmd/straw` liga as duas.

Regras:

- **Uma porta para escrever.** Toda mudança passa por uma função de `app`, depois de um backup. A confirmação é pedida na tela. O modo somente leitura ainda não existe.
- **A interface não reimplementa o chezmoi.** Ela chama `diff`, `apply` e `update`.
- **Programas rodam só pelo `proc`,** que evita o `faccessat2`, bloqueado em alguns Androids.
- **Sem dependências externas.**
- **Testes com um sistema falso,** sem tocar no aparelho.
- **Sem loop de atualização:** redesenhar só quando algo muda.

Em `internal/ui` há um arquivo por aba, e o estado, o toque e o desenho ficam em `app.go`, `app_update.go` e `app_view.go`.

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
- Telas e fases em `docs/dev/ROADMAP-interface.md`. Os addons aparecem como "Extras do shell", dentro de Config.
- Toque e teclado. Um painel em tela estreita, dois em tela larga.
- O botão de voltar fica sempre no mesmo lugar.
- Prévia antes de aplicar: tema e fonte no `config`, e "o que vai mudar" (`chezmoi diff`) em linguagem simples.
- Cores e ícones seguem o tema escolhido; emojis desligados por padrão, com opção de ligar.

## O que falta migrar

- `update` e `doctor` como subcomandos do binário `straw`, aposentando o `straw-ui`;
- Perfis, Scripts e addons ainda rodam pelo bash;
- com o binário único, o bash deixa de ser requisito no Alpine.

## O que não muda

- `install.sh` e os scripts do chezmoi continuam em bash.
- Segredos nunca entram no repositório.
- `allow-external-apps` continua `false`.
- Releases com sha256 e atestação de proveniência.

## Decisões (2026-11-30)

- **Documentação em `docs/`** (revisto em 2026-12-22): o que é para quem usa fica em `docs/`, o que é para quem desenvolve em `docs/dev/`.
- **Dados lidos do `straw.json`** (revisto em 2026-12-22): substitui a ideia de embutir os dados com `go:embed`. A origem continua sendo `.chezmoidata/`.
- **Nome do binário: `straw`.** O binário fica em `~/.local/share/strawdotez/bin/straw`, e o script bash (também `straw`) chama esse caminho.
