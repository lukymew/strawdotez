# Menu `straw`

Rode `straw`. Tudo funciona com toque (tocar e deslizar) e com teclado (setas e Enter).

## Abas

| Aba | O que faz |
|---|---|
| Início | Atualizar, ver o que muda, aplicar e desfazer |
| Status | Arquivos diferentes do que o chezmoi guarda; marque com a bolinha e aplique só eles; arquivo mudado no aparelho pergunta antes |
| Ger. | Arquivos gerenciados, por pasta |
| Fonte | Arquivos do repositório; Baixar e Histórico no GitHub; Salvar e Enviar ligam em Config, Avançado |
| Loja | Pacotes (busca, áreas, prévia antes de instalar), projetos do GitHub e perfis de pacotes |
| Config | Aparência, comportamento e extras do shell |
| Backup | Cria, restaura e apaga cópias dos dotfiles |
| Mais | Guardar no meu GitHub, comandos do straw e do chezmoi, doctor, atualizar, scripts, chave SSH, extras, versão e desinstalar |

## Config

Toque num botão para passar ao próximo valor e em **Aplicar** para gravar. Uma cópia é feita antes.

Nos temas (do Termux e do menu) e na fonte, as setas **‹** e **›** voltam e avançam.

Abrindo o grupo **Arrastar em cada aba** você escolhe o que o dedo faz em cada uma: move a seleção ou só rola a tela. O Backup já vem só rolando; as outras movem a seleção.

Ao abrir um arquivo, o texto aparece numa caixa com número de linha e cores.

Nos **Perfis**, ✔ marca um perfil todo instalado e ◐ um instalado em parte. Com o perfil aberto, tocar num pacote mostra o que ele é e, se faltar, o botão para instalar só ele. No **Backup**, **Ver arquivos** lista o que cada cópia guarda. As pastas abrem e fecham no toque (as que têm mudança já vêm abertas), com o tamanho e as linhas de cada arquivo. O arquivo tocado fica destacado. No que mudou há as abas Mudanças (só o que mudou, com as linhas em volta, o antigo primeiro) e Conteúdo. Em tela larga (tablet) a lista fica à esquerda e o arquivo à direita.

Em **Opções avançadas**, **Indicadores** (desligado por padrão) mostra no rodapé a RAM do menu e o tempo que a aba levou para abrir. **Carregar antes** (também desligado) consulta o Status em segundo plano assim que o menu abre; vale na próxima abertura.

- **Aparência:** shell, tema do Termux, fonte, logo (com editor para o logo próprio), prompt, idioma, perfil (celular ou tablet), tema do menu e jeito de mostrar a Loja.
- **Comportamento:** banner, boas-vindas do Termux e teclado ao abrir (vale quando o Termux for fechado e aberto de novo).
- **Extras:** emojis, nome e e-mail, e os addons do shell.

O tema do menu, a Loja e os emojis valem na hora. No Debian, Ubuntu e Alpine aparecem só as opções que fazem sentido lá.

### Temas do menu

Mudam só as telas do `straw`, não o terminal: Protótipo (padrão), Terminal, Argonaut, Dracula, Gruvbox (escuro e claro), Nord, Solarized (escuro e claro), Tomorrow Night, Material, Zenburn, Ubuntu e Matrix.

### Loja

- **Lista** (padrão): sem caixas, com a descrição de cada pacote.
- **Lista curta:** a descrição só no pacote destacado.
- **Caixas:** uma caixa por pacote.

## GitHub

Na aba **Fonte**: **Baixar** traz as mudanças e **Histórico** mostra o que já foi salvo. **Salvar** (guarda no aparelho) e **Enviar** (manda ao GitHub) ficam escondidos até serem ligados em Config, Avançado. Os dois mostram antes o que vai e pedem um segundo toque, e o que vai para um repositório público qualquer pessoa vê.

**Guardar no meu GitHub** (em Mais) guia o login, cria um repositório privado seu e já liga os dois. O `straw update` passa a trazer também as novidades do projeto; se brigarem com as suas mudanças, nada é alterado.

**O que vai para o repositório:** só o que você manda. Opções do menu, `~/Scripts` e `local.sh` ficam no aparelho.

Em tela larga (tablet), Status, Ger. e Fonte mostram a lista à esquerda e, à direita, o item destacado numa caixa com o código em cores.

## Backup

Cada mudança feita pelo menu guarda antes uma cópia dos arquivos gerenciados. As 10 mais novas ficam guardadas. Restaurar e Limpar pedem um segundo toque.

## Desinstalar

Em **Mais**, no fim da lista. Faz um backup em `~/straw-backup` e pede três confirmações. Sai o comando `straw` e o menu; as configurações do Termux, os logos, o tema, a fonte e os backups ficam. Os arquivos que você tinha antes de instalar o strawdotez não são recuperados.

Para voltar: `chezmoi apply` e depois `straw update`, ou rode o instalador de novo.

## Aplicar

O Aplicar do Início e do Status roda dentro do menu. Arquivo mudado no aparelho mostra a diferença e oferece Sobrescrever, Pular, Sobrescrever todos e Cancelar. Script pendente e erro seguem pelo terminal.

## Emojis

Desligados por padrão. Ligue em **Config > Extras**.

## Uso geral

**Levar mudanças para os dotfiles:** em Ger., **Adicionar arquivo** começa a gerenciar um ajuste do aparelho; em Status, **Guardar no dotfiles** leva a versão do aparelho (modelos `.tmpl` não). Nada é enviado ao GitHub.

A linha acima do rodapé diz o que o toque faz (em tela com 24 linhas ou mais); esperando confirmação, vira **Cancelar**. Na primeira abertura há uma apresentação de 3 telas, pulável; ela volta em Mais → Como usar.

**Logos:** em Config, tocar em **Logo** abre a lista com a prévia. **Novo logo** abre o seu editor (cole o desenho e salve); salvar vazio apaga. A escolha vale depois de **Aplicar**.
