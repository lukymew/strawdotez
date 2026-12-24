# Especificações do strawdotez

Como o sistema **é hoje**, tirado do código. Não é lista de desejos: o que falta aparece em "O que falta" no fim de cada documento.

## Ordem de leitura

| Documento | Cobre |
|---|---|
| [01 Visão geral](01-visao-geral.md) | As partes, as camadas e onde cada coisa fica no aparelho |
| [02 Menu](02-menu.md) | Telas, toque, deslizar e tela larga |
| [03 Sistema](03-sistema.md) | O que mexe nos arquivos: opções, backup, chezmoi |
| [04 Bash e chezmoi](04-bash-e-chezmoi.md) | Plano B, templates e instalação |
| [05 Testes e release](05-testes-e-release.md) | Como conferir e publicar |
| [06 Recursos por tela](06-recursos-por-tela.md) | Cada recurso e o código dele: tablet, scripts, loja, backup, perfis, extras |

A lista arquivo por arquivo está em [CODIGO.md](../CODIGO.md). O porquê das escolhas, em [DECISOES.md](../DECISOES.md).

## Formato

Cada documento abre com a tabela de situação e segue: para que serve, como funciona, regras que não podem quebrar, o que pode falhar, o que falta.

Quem mudar um comportamento, um formato em disco ou uma regra atualiza o documento no mesmo commit, e o "Conferido com".
