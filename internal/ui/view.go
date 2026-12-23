package ui

import (
	"fmt"
	"strings"

	"github.com/lukymew/strawdotez/internal/data"
)

// Theme controla cores e emojis.
type Theme struct {
	Color   bool
	Plain   bool // sem emojis
	Palette Palette
}

func (t Theme) c(code, s string) string {
	if !t.Color {
		return s
	}
	if alt, ok := t.Palette.colors[code]; ok {
		code = alt
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

// paint pinta o fundo da linha inteira, quando o tema tem fundo próprio.
func (t Theme) paint(line string, w int) string {
	if !t.Color || t.Palette.base == "" {
		return line
	}
	base := "\x1b[" + t.Palette.base + "m"
	pad := max(w-shown(line), 0)
	return base + strings.ReplaceAll(line, "\x1b[0m", "\x1b[0m"+base) + strings.Repeat(" ", pad) + "\x1b[0m"
}

// label tira os emojis do texto quando o tema é plain.
func (t Theme) label(s string) string {
	if !t.Plain {
		return s
	}
	return StripEmoji(s)
}

// colorSymbols são os emojis de antes do U+1F000 que o projeto usa (ou pode usar).
const colorSymbols = "⚙⚠⚡⚪⚫✅❌❓❗➕➖⭐⏳⌛ℹ"

// StripEmoji remove emojis e o espaço que vem depois deles.
func StripEmoji(s string) string {
	var b strings.Builder
	skip := false
	for _, r := range s {
		if r >= 0x1F000 || r == 0xFE0F || strings.ContainsRune(colorSymbols, r) {
			skip = true
			continue
		}
		if skip && r == ' ' {
			skip = false
			continue
		}
		skip = false
		b.WriteRune(r)
	}
	return b.String()
}

// cells estima a largura de uma string no terminal (emoji conta 2).
func cells(s string) int {
	n := 0
	for _, r := range s {
		n += runeCells(r)
	}
	return n
}

func runeCells(r rune) int {
	switch {
	case r < 0x2600: // quase todo o texto
		if r == 0x200D {
			return 0
		}
		return 1
	case r == 0xFE0F:
		return 0
	case r >= 0x1F000 || (r <= 0x27BF && r != 0x2714 && r != 0x2716 && r != 0x2718): // ✔ ✖ ✘ ocupam uma coluna
		return 2
	}
	return 1
}

// shown é a largura do que aparece na tela: como cells, sem contar os códigos de cor.
func shown(s string) int {
	n := 0
	for {
		i := strings.IndexByte(s, 0x1b)
		if i < 0 {
			return n + cells(s)
		}
		n += cells(s[:i])
		end := strings.IndexByte(s[i:], 'm')
		if end < 0 {
			return n + cells(s[i:])
		}
		s = s[i+end+1:]
	}
}

// fit corta s para caber em w células e completa com espaços.
func fit(s string, w int) string {
	var b strings.Builder
	n := 0
	for _, r := range s {
		cw := runeCells(r)
		if n+cw > w {
			break
		}
		b.WriteRune(r)
		n += cw
	}
	if n < w {
		b.WriteString(strings.Repeat(" ", w-n))
	}
	return b.String()
}

// clip corta s para caber em w células, sem completar com espaços.
func clip(s string, w int) string { return strings.TrimRight(fit(s, w), " ") }

// Botões do rodapé da tela de tools. A largura deles define onde o toque vale.
func (m *Model) backButton(d *data.Data) string { return "[ " + d.M("ui_back") + " ]" }

func (m *Model) actionButton(d *data.Data) string {
	n := len(m.Marked)
	switch {
	case n > 0 && m.Confirm:
		return "[ " + d.M("ui_confirm", n) + " ]"
	case n > 0:
		return "[ " + d.M("ui_install", n) + " ]"
	case m.NoMatch() && m.NameQuery() != "" && !m.SearchedRepo() && m.Search != nil:
		return "[ " + d.M("ui_search_btn") + " ]"
	case m.NoMatch() && m.NameQuery() != "" && m.Confirm:
		return "[ " + d.M("ui_confirm", 1) + " ]"
	case m.NoMatch() && m.NameQuery() != "":
		return "[ " + d.M("ui_install", 1) + " ]"
	}
	return ""
}

// View monta a tela inteira como texto (linhas separadas por \n).
func View(m *Model, d *data.Data, th Theme) string {
	vis := m.Visible()
	w := m.W
	if w < 20 {
		w = 20
	}
	var lines []string

	title := th.label(d.M("ui_title"))
	count := fmt.Sprintf("%d/%d", len(vis), len(m.All))
	pad := w - cells(title) - cells(count) - 2
	if pad < 1 {
		pad = 1
	}
	if !m.compact() {
		lines = append(lines, th.c("1;36", " "+title)+strings.Repeat(" ", pad)+th.c("2", count))
		lines = append(lines, th.c("2", strings.Repeat("─", w)))
	}
	search := " " + th.c("33", "🔎 ") + string(m.Query) + th.c("7", " ")
	lines = append(lines, search)

	rows := m.Rows()
	for _, r := range m.listRows(vis) {
		i := r.item
		e := vis[r.group]
		if i < 0 {
			lines = append(lines, th.c("1;35", " "+fit(th.label(d.M("group_"+e.Group)), w-2)))
			continue
		}
		mark := "  "
		switch {
		case m.Installed[e.Pkg]:
			mark = th.c("32", "✔ ")
		case m.Marked[e.Pkg]:
			mark = th.c("1;33", "● ")
		}
		text := fit(fmt.Sprintf("%-14s %s", e.Pkg, e.Label()), w-5)
		line := " " + mark + text
		if i == m.Cursor {
			line = th.c("7", " "+stripMark(m, e.Pkg)+text+" ")
		}
		lines = append(lines, line)
	}
	if len(vis) == 0 {
		msg := d.M("tools_none")
		if len(m.Query) > 0 && m.NameQuery() != "" {
			if !m.SearchedRepo() && m.Search != nil {
				msg = d.M("ui_nomatch_search")
			} else {
				msg = d.M("ui_nomatch_name", m.NameQuery())
			}
		}
		lines = append(lines, " "+th.c("2", clip(msg, w-1)))
	}
	for len(lines) < m.listY()+rows {
		lines = append(lines, "")
	}
	if !m.compact() {
		lines = append(lines, th.c("2", strings.Repeat("─", w)))
	}
	m.backW, m.actionW = cells(m.backButton(d)), cells(m.actionButton(d))
	footer := " " + th.c("36", m.backButton(d))
	used := 1 + cells(m.backButton(d))
	m.quitW = 0
	if m.CanQuit {
		quit := "[ " + d.M("quit_btn") + " ]"
		m.quitW = cells(quit)
		footer += "  " + th.c("31", quit)
		used += 2 + m.quitW
	}
	if b := m.actionButton(d); b != "" {
		footer += "  " + th.c("1;33", b)
		used += 2 + cells(b)
		if n := len(m.Marked); n > 0 {
			if s := d.M("ui_selected", n); used+2+cells(s) <= w {
				footer += "  " + th.c("2", s)
			}
		}
	} else if w-used > 12 {
		footer += "  " + th.c("2", clip(d.M("ui_hint"), w-used-3))
	}
	lines = append(lines, footer)
	return strings.Join(lines, "\n")
}

// stripMark devolve a marca sem cor, para a linha do cursor (já vem invertida).
func stripMark(m *Model, pkg string) string {
	switch {
	case m.Installed[pkg]:
		return "✔ "
	case m.Marked[pkg]:
		return "● "
	}
	return "  "
}

// plain tira as cores de uma linha.
func plain(s string) string {
	var b strings.Builder
	for {
		i := strings.IndexByte(s, 0x1b)
		end := -1
		if i >= 0 {
			end = strings.IndexByte(s[i:], 'm')
		}
		if end < 0 {
			b.WriteString(s)
			return b.String()
		}
		b.WriteString(s[:i])
		s = s[i+end+1:]
	}
}
