# Arquitetura

English: [ARCHITECTURE.en.md](ARCHITECTURE.en.md)

Como o strawdotez está organizado. O que cada arquivo faz está no [mapa do código](CODIGO.md).

## Visão geral

```text
                 GitHub (repositório e releases)
                    |                     |
          install.sh / straw update   binário straw
                    v                     |
   chezmoi: templates + .chezmoidata      |
      |                  |                |
      v                  v                v
 ~/.bashrc, ~/.zshrc,  straw.json  ->  straw em Go (menu)
 ~/.termux/            messages.sh ->  straw em bash (plano B)
```

São três partes:

1. **A configuração do shell:** templates que o chezmoi transforma nos arquivos da HOME.
2. **O `straw` em Go:** o menu e os comandos `doctor` e `tools`.
3. **O `straw` em bash:** instala, atualiza, roda scripts, perfis e addons, e faz o trabalho quando não há binário.

## Princípios

1. **O chezmoi manda nos nomes da raiz.** `dot_*`, `private_dot_*`, `.chezmoiscripts/`, `.chezmoidata/`, `.chezmoitemplates/` e `.chezmoiexternal.toml.tmpl` ficam onde estão.
2. **Instalação em bash.** `install.sh` e os scripts do chezmoi rodam antes de haver qualquer coisa instalada.
3. **Recurso novo só em Go.** O bash recebe correção de bug.
4. **Quem usa não precisa saber de chezmoi.** O `straw` é a porta de entrada.
5. **O menu não envia nada ao GitHub.** Ele só baixa versões novas.

## Camadas do menu

```text
cmd/straw        monta as dependências e executa o que a tela pede
    |
internal/ui      desenha e interpreta toque e tecla
    |  (interfaces: Backups, Repo, Settings, Catalog, Uninstaller)
internal/app     lê e grava no aparelho, chama o chezmoi
    |
internal/proc    único lugar que roda programas
```

- A tela não roda comando nem grava arquivo; por isso os testes usam versões falsas.
- Toda mudança passa por um backup antes e, na tela, por um segundo toque.
- A interface não reimplementa o chezmoi: chama `diff`, `apply` e `update`.
- Sem dependências externas em Go.
- A tela só redesenha o que mudou, sem loop.

## Como um toque vira ação

1. Ao desenhar, cada tela registra áreas tocáveis (`zone`).
2. O toque chega como tecla (`keys.go`), e `App.Update` decide pelo `id` da área.
3. `Update` devolve uma `Action`; o laço (`app_run.go`) executa, mostrando o terminal só quando é preciso.

## Dados

A fonte é `.chezmoidata/`. O chezmoi gera o `straw.json` (para o Go) e os `.tsv` e `messages.sh` (para o bash). Não usamos `go:embed`, porque os dados são YAML e a biblioteca padrão não lê YAML.

O menu lê os dados **instalados**: texto novo só aparece depois de `chezmoi update`. Binário e dados precisam ser da mesma versão, e o `straw update` traz os dois.

## Publicação

O dono cria a release com `gh release create`; o workflow anexa `straw-linux-amd64`, `straw-linux-arm64`, `install.sh` e `SHA256SUMS`, com atestado de origem. O `straw update` baixa o binário da última release e confere o sha256.

## O que falta migrar

- `update` como subcomando do binário.
- Scripts, perfis e addons ainda são executados pelo bash.
- Com o binário único, o bash deixa de ser requisito no Alpine.
