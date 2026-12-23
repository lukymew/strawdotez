# Solução de problemas

English: [TROUBLESHOOTING.md](TROUBLESHOOTING.md)

Comece por `straw doctor`. Ele confere o ambiente e os pacotes e sai com erro se algo estiver errado.

## `straw: command not found` ou subcomando desconhecido
Os arquivos ainda não foram aplicados. Rode:

```
chezmoi init -S ~/strawdotez && chezmoi apply -S ~/strawdotez
```

Depois abra uma nova sessão (ou rode `reload`).

## `straw doctor` ou `straw tools` diz que falta o binário
Não foi possível baixar o binário `straw` (sem internet, ou a release não tem binário para a sua arquitetura). O resto continua funcionando em bash. Para tentar de novo, rode `straw update` ou o instalador, ou fixe uma versão:

```
bash install.sh --version vX.Y.Z
```

## Os emojis aparecem quebrados
Use uma fonte com suporte a emoji, ou desligue-os em um comando:

```
STRAW_PLAIN=1 straw
```

## `straw tools` fica estranho em terminal pequeno
Use a lista simples, sem a tela interativa:

```
STRAW_UI_SIMPLE=1 straw tools
```

## Um pacote aparece como faltando depois de instalado
Rode `pkg update` e depois `straw doctor` de novo. Um pacote só conta como instalado quando o dpkg diz `install ok installed`.

## `Permission denied` ao gravar em `/tmp`
O Termux não tem `/tmp` gravável. Use `$TMPDIR`.

## Meu `termux.properties` mudou
Antes de sobrescrever, o setup salva a sua versão em `~/.termux/termux.properties.bak`. Compare os dois e rode `termux-reload-settings`.

## O menu abre num tamanho ruim
O menu do `fzf` usa metade da tela, embaixo. Mude em `FZF_DEFAULT_OPTS` (arquivo `env_common`) se preferir outro tamanho.

## `pkg` falha com 429 ou `CANNOT LINK EXECUTABLE`
O espelho do Termux está desatualizado ou limitou os pedidos. Rode `termux-change-repo`, escolha o repositório principal e um espelho só (por exemplo `packages.termux.dev`), depois `pkg update && pkg upgrade`.

## `straw doctor` ou `straw tools` morre com `bad system call`
Versões anteriores à v1.4.1 travam em aparelhos Android que bloqueiam a chamada `faccessat2`. Instale de novo para receber o binário corrigido: `curl -fsSL https://raw.githubusercontent.com/lukymew/strawdotez/main/install.sh | bash`.

## Debian/Ubuntu: `open /data/local/tmp/...: no such file or directory`
No proot a pasta temporária herdada do Android não existe. As versões a partir da v1.5.1 definem isso por você. Numa instalação mais antiga, rode `export TMPDIR=/tmp` e aplique de novo (`chezmoi apply`).

## O instalador que rodei é uma cópia velha
O `raw.githubusercontent.com` guarda os arquivos em cache por alguns minutos depois de um push. Acrescente um parâmetro descartável para furar o cache: `curl -fsSL "https://raw.githubusercontent.com/lukymew/strawdotez/main/install.sh?$(date +%s)" | bash`.

## Debian/Ubuntu: a hora do prompt está 3 horas errada
O proot não conhece o seu fuso e usa UTC. Coloque no seu arquivo pessoal, que as atualizações nunca sobrescrevem: `mkdir -p ~/.config/strawdotez && echo 'export TZ="<-03>3"' >> ~/.config/strawdotez/local.sh` (é o horário de Brasília; use um nome como `America/Sao_Paulo` se o `tzdata` estiver instalado).

## O chezmoi pergunta `.zshrc has changed since chezmoi last wrote it`
Você editou um arquivo que o projeto gerencia. Escolha `diff` para ver as suas linhas, passe-as para `~/.config/strawdotez/local.sh` (o bash e o zsh carregam esse arquivo e ele nunca é sobrescrito) e responda `overwrite`.

## `straw config` mostra uma versão antiga de um perfil ou arquivo
O `straw config` e o `chezmoi update` usam `~/.local/share/chezmoi`, e não um clone como `~/strawdotez`, onde você desenvolve. Envie as suas mudanças e rode `chezmoi update`, ou use `chezmoi apply -S ~/strawdotez`.

## As teclas extras aparecem no topo, com um vão acima do teclado
Pode acontecer com `fullscreen = true` junto de `use-fullscreen-workaround = true` no `termux.properties`. Tente colocar os dois em `false` e rode `termux-reload-settings`.

## Ainda travado?
Abra uma issue com a saída de `straw doctor` e `straw version`. Nunca cole tokens, chaves ou e-mails. Veja o [SECURITY.md](SECURITY.md).
