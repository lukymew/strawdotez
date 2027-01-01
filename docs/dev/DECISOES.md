# Decisões

O que já foi decidido. Não desfaça nem proponha de novo sem o dono pedir. O detalhe de cada versão está no [CHANGELOG](../../CHANGELOG.md).

## Projeto

| Decisão | Motivo |
|---|---|
| Foco no Termux; Debian, Ubuntu e Alpine são extras | o dono usa só o celular e o tablet |
| Dotfiles de PC são outro projeto | manter este enxuto |
| Tradução de documentos pausada (2027-01-01) | economizar; mensagens seguem nos dois idiomas |
| Sem Fedora (2027-01-01) | fora do suporte definido |
| Não dividir tudo por sistema: só os dados e o que existe num sistema só | proteger o Termux |
| Sem nome, e-mail ou segredo no repositório | é público |
| `allow-external-apps = false` | impede outros apps de rodar comandos |
| Nunca tela cheia e sem beep | preferência do dono; há teste |
| Sem crédito ao Dev Core Termux | decisão do dono |

## Arquitetura

| Decisão | Motivo |
|---|---|
| Menu em Go (antes se pensou em Rust) | velocidade e gasto de bateria no celular |
| Interface própria, sem biblioteca externa | binário pequeno e build rápido |
| Outra linguagem além de bash e Go só se for claramente melhor (2027-01-01) | explicar antes o motivo e o que instalar no Termux |
| O bash fica como plano B, sem recurso novo | o sistema continua usável sem o binário |
| Camadas `ui` → `app` → sistema | tela testável sem tocar no aparelho |
| O Go lê `straw.json`, sem `go:embed` | os dados são YAML, e a origem continua em `.chezmoidata/` |
| A tela só redesenha o que mudou, sem loop | não piscar nem gastar bateria |
| Backup antes de toda mudança; sem backup, não muda | poder desfazer |

## Aparência e uso

| Decisão | Detalhe |
|---|---|
| Seguir o protótipo o mais fielmente possível | cores padrão dele; onde divergir, vale o que existe no repositório |
| Só mostrar o que existe | nada de comando ou extra inventado |
| Emojis desligados por padrão | com a opção desligada não aparece nenhum, nem ícone de pasta |
| Caixas no Início, nas abas, em Config, Backup e Mais | listas de arquivos e da Loja são linhas |
| Loja: três jeitos de mostrar | lista (padrão, com descrições), lista curta e caixas |
| Área do pacote em roxo, com letra normal | |
| Projetos saíram da Loja | o dono pediu em 2026-12-24; substitui a decisão de 2026-12-22 |
| Deslizar o dedo move o destaque | como no Início, em Config, Backup, Loja e arquivos |
| Mudanças em arquivos pedem um segundo toque | restaurar, limpar, aplicar, desfazer, atualizar |
| Temas do menu com fundo próprio | pintam a tela toda do Termux; o tema do terminal é outra opção |
| Dracula segue o tema do VS Code | e cada tema tem sua cor principal |
| Teclado ao abrir é opção na Config | vale depois de fechar e abrir o Termux |
| Desinstalar tira só o programa | faz backup em `~/straw-backup`, pede três confirmações e mantém as configurações |

## Rejeitado

- Letra minúscula sobrescrita na área dos pacotes: ilegível.
- Ícone "▸" nas pastas: o dono não gostou.
- Ícone de pasta aparecendo com os emojis desligados.
- Moldura em volta da tela, linhas, pontinhos e faixas pretas na barra.
- Caixas unidas ou uma única caixa na Config.
- Agrupar arquivos como "Local" e "Termux" a cada cinco: a ideia foi abandonada.
- Prévia das configurações do Termux além da prévia de cores: complicava demais.

## GitHub fora do menu

Em 2026-12-24 o dono pediu para tirar do menu Baixar, Salvar, Enviar, Histórico, a chave SSH e a ideia de "Guardar no meu GitHub": complicava para quem só usa o projeto. O git continua no terminal. Não propor de novo.

## Menu enxuto

Em 2026-12-24 o dono pediu para tirar a aba Fonte (deu lugar a Scripts), a tela de comandos das ferramentas (repetia o Mais) e as opções que abriam o menu em bash. Não propor de volta.

## Histórico curto

| Versões | O que entrou |
|---|---|
| 1.0 | instalação com chezmoi, bash e zsh, pt e en |
| 1.1 a 1.4 | CI, `straw` em bash, `doctor` e `tools` em Go, temas e fontes |
| 1.5 | Debian e Ubuntu |
| 1.6 | addons, scripts e perfis |
| 1.7 e 1.8 | começo do `straw` em Go |
| 1.9 | menu com abas e toque, backup, Config, logos, Alpine |
| 1.10 e 1.11 | menu como no protótipo, Loja, temas, desinstalar, documentação; depois o enxugamento |

Em 2026-12-01 a Store (addons) saiu dos menus. Depois a aba **Loja** passou a ser de pacotes (os projetos saíram em 2026-12-24), e os addons viraram "Extras do shell" na Config.
