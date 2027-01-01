# Sistema

| | |
|---|---|
| **Situação** | Implementado |
| **Módulos** | `internal/app` |
| **Fontes principais** | `backup.go`, `diff.go`, `config.go`, `chezmoi.go`, `add.go` |
| **Conferido com** | versão 1.11.5, 2026-12-24 |

## Para que serve

É a única parte em Go que lê e grava no aparelho.

## Como funciona

**Opções.** `Apply` confere os valores, faz backup, grava no `chezmoi.toml` e roda `chezmoi apply` uma vez.

**Backup.** `tar.gz` dos arquivos gerenciados e do `chezmoi.toml`. Não repete cópia igual à última e guarda 10. `Restore` salva o estado atual antes.

**Exportar e importar.** `Export` copia a cópia para Downloads; `Import` lê o arquivo mais novo, recusa caminho fora da HOME ou através de atalho do próprio arquivo, fica só com os arquivos que um backup tem (`importable`; do `chezmoi.toml`, só as escolhas), e só acrescenta à lista.

**Ver arquivos.** `Read` devolve as diferenças e o texto guardado numa leitura só; a última cópia aberta fica na memória. `Context` acrescenta 2 linhas iguais em volta de cada mudança.

**Arquivos.** `Add` usa `chezmoi add --secrets=error`; `ReAdd` não vale para templates (`.tmpl`). Nomes que parecem segredo não são oferecidos.

## Regras

- Backup antes de qualquer mudança.
- Caminho de dentro de um backup tem que ser local (`filepath.IsLocal`).
- O menu não envia nada ao GitHub. Versões novas chegam pelo `straw update`.

## O que pode falhar

Sem chezmoi no `PATH`, Status e Ger. mostram o erro. `Restore` não apaga arquivos criados depois da cópia.

## O que falta

Esquecer e editar um arquivo gerenciado; conferir o conteúdo (não só o nome) antes de salvar.
