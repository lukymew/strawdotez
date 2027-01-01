# Menu `straw`

English: [MENU.en.md](MENU.en.md)

Rode `straw`. Tudo funciona com toque (tocar e deslizar) e com teclado (setas e Enter).

## Abas

São oito.

| Aba | O que faz |
|---|---|
| Início | Os botões do dia a dia (abaixo) |
| Status | Arquivos diferentes do que o chezmoi guarda: ver a diferença, marcar e aplicar |
| Ger. | Arquivos gerenciados, por pasta; ver o conteúdo e adicionar um arquivo seu |
| Scripts | Os scripts do projeto e os seus: rodar e criar |
| Loja | Pacotes (busca, áreas, prévia antes de instalar) e perfis de pacotes |
| Config | Aparência, comportamento, emojis, arrastar, opções avançadas e extras do shell |
| Backup | Criar, ver, restaurar e apagar cópias dos dotfiles; exportar e importar |
| Mais | Diagnóstico, Atualizar, extras do shell, Como usar, Ajuda e Desinstalar |

## Início

| Botão | O que faz |
|---|---|
| Atualizar | Baixa a versão nova do projeto e aplica |
| Ver o que muda | Só mostra o que seria alterado |
| Aplicar | Põe os arquivos do projeto na sua HOME |
| Desfazer | Volta à última cópia de segurança |
| Pacotes | Abre a Loja |
| Ajuda | Versão e ajuda |
| Sair | Fecha o menu |

Atualizar, Aplicar e Desfazer pedem um segundo toque e fazem uma cópia antes. Atualizar e Aplicar só mexem nos arquivos gerenciados pelo chezmoi; Desfazer volta a cópia inteira, inclusive `~/Scripts` e `~/.config/strawdotez`.

## Status e Ger.

- Com 8 arquivos ou mais aparece **Buscar arquivo** (ou a tecla `/`): digite parte do nome. No Ger. a busca olha todas as pastas; **Limpar** (ou Esc) volta à lista.
- Em **Status**, a bolinha marca o arquivo (Espaço no teclado). Com algo marcado, **Prévia** e **Aplicar** aparecem no alto.
- Arquivo mudado no aparelho não é sobrescrito sem perguntar: **Sobrescrever**, **Pular**, **Sobrescrever todos** ou **Cancelar**, com a diferença na tela.
- Ao abrir um arquivo mudado no Status, **Guardar no dotfiles** leva a versão do aparelho para a cópia dos dotfiles (modelos `.tmpl` não).
- Em **Ger.**, **Adicionar arquivo** passa a gerenciar um ajuste seu. A lista oferece arquivos de texto ocultos da HOME e de `~/.config`, e deixa de fora o que parece senha ou chave.

Nada disso é enviado ao GitHub: fica na cópia dos dotfiles deste aparelho.

## Config

Toque num botão para passar ao próximo valor e em **Aplicar** para gravar. Uma cópia é feita antes. Nos temas e na fonte, as setas **‹** e **›** voltam e avançam.

- **Aparência:** shell, tema do Termux, fonte, logo (com editor para o seu), prompt, idioma, perfil (celular ou tablet), tema do menu e jeito de mostrar a Loja.
- **Comportamento:** banner, boas-vindas do Termux e teclado ao abrir (vale quando o Termux for fechado e aberto de novo).
- **Extras:** emojis (desligados por padrão).
- **Arrastar em cada aba:** o dedo move a seleção ou só rola. O Backup já vem só rolando.
- **Opções avançadas:** **Indicadores** mostra no rodapé a RAM e o tempo de abertura da aba; **Carregar antes** consulta o Status em segundo plano (vale na próxima abertura). Os dois vêm desligados.
- **Extras do shell:** ligar e desligar grupos de funções.

O tema do menu, a Loja e os emojis valem na hora. No Debian, Ubuntu e Alpine aparecem só as opções que fazem sentido lá.

Nome e e-mail do git, e as outras opções, também mudam no terminal com `straw config`.

**Temas do menu** (não mudam o terminal): Protótipo (padrão), Terminal, Argonaut, Dracula, Gruvbox (escuro e claro), Nord, Solarized (escuro e claro), Tomorrow Night, Material, Zenburn, Ubuntu e Matrix.

**Logos:** tocar em **Logo** abre a lista com a prévia. **Novo logo** abre o editor; salvar vazio apaga. A escolha vale depois de **Aplicar**.

## Loja

- **Pacotes:** busca, áreas, marcar vários e **Prévia** antes de instalar. Três jeitos de mostrar: lista (padrão), lista curta e caixas.
- **Perfis:** ✔ marca um perfil todo instalado e ◐ um instalado em parte. Com o perfil aberto, tocar num pacote mostra o que ele é e permite instalar só ele.

## Backup

Cada mudança feita pelo menu guarda antes uma cópia dos arquivos gerenciados e das escolhas; as 10 mais novas ficam, no próprio aparelho. **Ver arquivos** mostra o que cada cópia guarda, com as abas Mudanças e Conteúdo. Restaurar e Limpar pedem um segundo toque.

O backup leva também a pasta `~/.config/strawdotez` (addons, perfis, logo e `local.sh`) e a `~/Scripts`. **Restaurar** volta esses arquivos à versão da cópia; o estado atual é guardado antes, e arquivos criados depois não são apagados.

### Levar para outro aparelho

No fim da aba Backup:

1. No aparelho de origem, **Exportar** (pede um segundo toque). A cópia mais recente vira um arquivo `strawdotez-backup-DATA.tar.gz` em `~/straw-backup`, que só o seu usuário lê.
2. Copie o arquivo para fora (por exemplo, para Downloads, depois de `termux-setup-storage`), mande para o outro aparelho e deixe-o lá em Downloads, na HOME ou em `~/straw-backup`:

       cp ~/straw-backup/strawdotez-backup-*.tar.gz ~/storage/downloads/
3. Lá, **Importar** põe o arquivo na lista de cópias. Nada muda até você tocar em **Restaurar**. A importação pega o arquivo mais novo que não seja uma cópia deste aparelho. Só entram os arquivos gerenciados e as escolhas; os outros são ignorados, inclusive `~/Scripts` e `~/.config/strawdotez` (ao trocar de aparelho, copie-os à parte), e o perfil celular ou tablet continua o do aparelho. Importe apenas arquivos que você mesmo exportou.

O arquivo tem seus dotfiles (inclusive nome e e-mail do git), `~/Scripts` e `~/.config/strawdotez`, que podem ter senhas: se copiou para Downloads, apague de lá depois (outros apps leem essa pasta). Se passar de 20 MB, o menu avisa e exporta sem essas duas pastas. A cópia leva também o perfil (celular ou tablet); ajuste na Config se o outro aparelho for diferente.

## Tela larga

No tablet, Status, Ger. e Backup mostram a lista à esquerda e, à direita, o arquivo destacado, com o código em cores.

## Desinstalar

Em **Mais**, no fim da lista. Faz um backup em `~/straw-backup` e pede três confirmações. Saem o comando `straw` e o menu, e o `chezmoi apply` não os traz de volta (para reinstalar, rode o instalador de novo); as configurações do Termux, os logos, o tema, a fonte e os backups ficam. Os arquivos que você tinha antes de instalar não são recuperados.

Para voltar: `chezmoi apply` e depois `straw update`, ou rode o instalador de novo.

## Ajuda na tela

A linha acima do rodapé diz o que o toque faz (em tela com 24 linhas ou mais); esperando confirmação, vira **Cancelar**. A apresentação de 3 telas aparece na primeira abertura e volta em Mais → Como usar.
