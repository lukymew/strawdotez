package ui

import (
	"slices"
	"strings"
	"unicode"
)

// Cores para ler código: comentário apagado, texto entre aspas amarelo, palavra de
// comando e marcação de template roxas, nome de opção azul. Serve para shell, yaml,
// toml e properties, sem conhecer cada linguagem a fundo.

var keywords = []string{"if", "then", "elif", "else", "fi", "for", "while", "do", "done", "case",
	"esac", "function", "return", "local", "export", "alias", "source", "func", "package", "import"}

// highlight pinta uma linha já cortada na largura; os códigos não ocupam colunas.
func (t Theme) highlight(s string) string {
	trimmed := strings.TrimSpace(s)
	switch {
	case trimmed == "":
		return s
	case strings.HasPrefix(trimmed, "#"), strings.HasPrefix(trimmed, "//"):
		return t.c("90", s)
	case strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]"):
		return t.c("1;36", s)
	}
	r := []rune(s)
	var out strings.Builder
	first := true // a primeira palavra da linha pode ser o nome de uma opção
	for i := 0; i < len(r); {
		j := i + 1
		switch {
		case r[i] == '#' && i > 0 && r[i-1] == ' ':
			out.WriteString(t.c("90", string(r[i:])))
			return out.String()
		case r[i] == '{' && j < len(r) && r[j] == '{':
			for j < len(r) && !(r[j] == '}' && r[j-1] == '}') {
				j++
			}
			j = min(j+1, len(r))
			out.WriteString(t.c("35", string(r[i:j])))
			first = false
		case r[i] == '"' || r[i] == '\'':
			for j < len(r) && r[j] != r[i] {
				j++
			}
			j = min(j+1, len(r))
			out.WriteString(t.c("33", string(r[i:j])))
			first = false
		case isWord(r[i]):
			for j < len(r) && isWord(r[j]) {
				j++
			}
			word := string(r[i:j])
			rest := strings.TrimLeft(string(r[j:]), " ")
			switch {
			case slices.Contains(keywords, word):
				out.WriteString(t.c("35", word))
			case first && (strings.HasPrefix(rest, ":") || strings.HasPrefix(rest, "=")):
				out.WriteString(t.c("36", word))
			default:
				out.WriteString(t.c("37", word))
			}
			first = false
		default:
			out.WriteRune(r[i])
		}
		i = j
	}
	return out.String()
}

func isWord(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-' || r == '.'
}

// isDiff separa uma diferença de um arquivo comum: numa lista yaml, "- x" não é remoção.
func isDiff(lines []string) bool {
	return slices.ContainsFunc(lines, func(l string) bool {
		return strings.HasPrefix(l, "diff --git") || strings.HasPrefix(l, "@@")
	})
}

// codeLine é uma linha do detalhe com as cores dela.
func (a *App) codeLine(l string, diff bool) string {
	if !diff {
		return a.Th.highlight(l)
	}
	color := "37"
	switch {
	case strings.HasPrefix(l, "+"):
		color = "32"
	case strings.HasPrefix(l, "-"):
		color = "31"
	case strings.HasPrefix(l, "@@"):
		color = "36"
	}
	return a.Th.c(color, l)
}

// noWideEmoji troca emoji de dentro do arquivo por um ponto: cada terminal mede a
// largura de um jeito, e um deles entortaria a caixa.
func noWideEmoji(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == 0xFE0F || r == 0x200D:
			return -1
		case r >= 0x1F000:
			return '·'
		}
		return r
	}, s)
}
