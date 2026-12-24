# Guia de manutenção

Para quem (pessoa ou IA) pegar o projeto sem ter visto as conversas anteriores. Escrito em 2026-12-22. Se o código discordar deste texto, vale o código: corrija o texto no mesmo commit.

Veja também [DECISOES.md](DECISOES.md) e [CODIGO.md](CODIGO.md).

## O projeto em um parágrafo

Dotfiles do Termux (celular e tablet), gerenciados com chezmoi, que também funcionam no Debian, Ubuntu e Alpine. Tem três partes: os templates de shell (bash e zsh), o `straw` em bash (plano B) e o `straw` em Go, um menu com abas e toque que segue o protótipo `docs/prototipo/interface.html`.

## O dono

- Fala português informal, às vezes com erros de digitação, por texto ou voz.
- Só usa o celular (Termux, Gboard).
- Quer respostas curtas, um passo por vez.
- Quando faz uma pergunta ou pede opinião, **responda; não implemente**.
- Confirme antes de qualquer coisa destrutiva e faça backup antes de mudar arquivos.
- Quer o código limpo, modular e otimizado.

## Onde as coisas ficam no aparelho

| Caminho | O que é |
|---|---|
| `~/strawdotez` | clone de desenvolvimento |
| `~/.local/share/chezmoi` | cópia instalada, usada por `chezmoi update` e pelo menu |
| `~/.local/share/strawdotez/bin/straw` | binário do menu em Go |
| `~/.local/bin/straw` | script bash (chama o binário se existir) |
| `~/.local/share/strawdotez/straw.json` | textos e catálogo que o Go lê, gerado pelo chezmoi |
| `~/.local/share/strawdotez/backups/` | cópias feitas pelo menu (10 mais novas) |
| `~/.config/chezmoi/chezmoi.toml` | escolhas do usuário (seção `[data]`) |
| `~/.config/strawdotez/` | `theme`, `emoji`, `store-view`, `logo.txt`, `addons/`, `profiles/`, `local.sh` |

## Como entregar uma mudança

Se você não pode dar push, gere um patch com **nome novo a cada vez** (repetir o nome já fez o celular aplicar o arquivo velho) e mande o bloco de comandos:

```sh
cd ~/strawdotez && git pull &&
git apply ~/storage/downloads/NOME.patch &&
go test ./... &&
git add -A && git commit -m "mensagem" && git push &&
chezmoi update &&
go build -trimpath -ldflags "-s -w" -o ~/.local/share/strawdotez/bin/straw ./cmd/straw
```

- `chezmoi update` só é necessário se mudaram textos, templates ou `.chezmoidata/`.
- A compilação só é necessária se mudou código Go.
- Confira antes o que já está em `origin/main`. Prefira um patch único a vários que dependem um do outro.

## Antes de entregar

```sh
gofmt -l cmd internal
go vet ./... && go test ./...
python3 scripts/check-i18n.py
bash scripts/testar.sh
```

E siga o [CHECKLIST.md](CHECKLIST.md). Teste o patch num clone limpo.

## Armadilhas

- **Texto novo no menu:** crie `straw_nome` em `pt` e `en` no `.chezmoidata/i18n.yaml` e use `"nome"` no Go. O texto só chega ao aparelho depois de push e `chezmoi update`; sem isso o menu mostra o nome da chave.
- **Arquivo ou pasta nova na raiz:** acrescente ao `.chezmoiignore`, senão o chezmoi copia para o HOME.
- **Arquivo gerado novo do programa:** acrescente a `programFiles` em `internal/app/uninstall.go`.
- **Opção nova na Config:** ela passa por `.chezmoi.toml.tmpl` (para sobreviver ao `chezmoi init`), `internal/app/config.go` (`Keys`, `Options`, `defaults`, `isBool`), `internal/ui/config.go` (`configKeys`) e i18n.
- **Aba nova:** `tabs.go` (`appTabs`, `tabIcons`), `header.go` (`screenKeys`), `app_view.go`, `app_update.go`, um arquivo próprio e um teste.
- **Cores:** na UI use os códigos ANSI padrão (`36`, `90`, `2`...). O tema troca cada um em `palette.go`. Cor escrita direto ignora o tema.
- **Emojis:** desligados por padrão. Todo texto passa por `Theme.label`; ícones só aparecem com `Th.Plain == false`.
- **Largura:** meça com `cells()`, nunca com `len()`.
- **Programas externos:** use `internal/proc` (alguns Androids bloqueiam `faccessat2`).
- **Termux:** nunca tela cheia e sem beep. Mudar `termux.properties`, mesmo um comentário, faz o script do chezmoi copiá-lo de novo por cima do do usuário (guardando um `.bak`).
- **Releases:** o `straw update` baixa o binário da última release. Um binário compilado à mão é substituído se a release tiver outro.

## Estado em 2026-12-24

- Última release: **v1.11.3**, com o menu novo. Depois dela: Salvar e Enviar escondidos, prévia guardada e Guardar no meu GitHub (ver CHANGELOG, Unreleased).
- O menu não foi conferido por completo no aparelho: Status (marcar e aplicar), Ger., Fonte, SSH, temas, Backup e "Teclado ao abrir".
- O "Teclado ao abrir" e os templates alterados não foram testados com um chezmoi real no ambiente de desenvolvimento.

## Pendências conhecidas

- Guardar no meu GitHub não foi testado com o GitHub de verdade.
- Status trava um pouco: `loadFiles` roda o chezmoi na própria tela. Carregar em segundo plano resolveria.
- Próximos passos pedidos: ver [ROADMAP-interface.md](ROADMAP-interface.md). Do protótipo, falta: busca de ações (Ctrl+P), tela de distro, atualização seletiva e modo somente leitura. Todos opcionais.
- Perfis, Scripts e addons ainda são executados pelo bash.
- `config.go`, `model.go`, `store.go` (ui) e `backup.go` (app) passam um pouco de 300 linhas.
- A desinstalação não recupera os arquivos de antes da instalação, porque eles não são guardados.
