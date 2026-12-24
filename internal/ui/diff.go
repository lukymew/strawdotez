package ui

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/lukymew/strawdotez/internal/app"
)

const (
	sideBySide = 80  // a partir desta largura, cópia e atual ficam lado a lado
	maxRows    = 100 // diferenças mostradas de uma vez
	maxWraps   = 4   // linhas de tela para uma linha comprida

	contextLines = 2 // linhas iguais mostradas em volta de cada mudança
)

// openFile abre ou fecha um arquivo da lista. O mudado começa nas diferenças; os
// outros mostram o que está guardado na cópia.
func (a *App) openFile(f app.BackupFile) {
	p := &a.bkp
	closing := p.open == f.Name
	p.open, p.rows, p.text, p.whole = "", nil, nil, false
	if closing {
		return
	}
	var err error
	p.peek = 0
	p.rows, p.text, err = a.Backups.Read(p.shown, f.Name)
	if f.State != app.Changed {
		p.rows = nil
	}
	if err != nil {
		p.msg, p.rows = a.D.M("bkp_fail", err.Error()), nil
		return
	}
	p.open = f.Name
}

// showWhole troca a aba do arquivo mudado.
func (a *App) showWhole(whole bool) { a.bkp.whole = whole }

// fileTabs desenha as duas abas do arquivo mudado.
func (a *App) fileTabs(w int, side func(string) string) block {
	changes, content := " "+a.D.M("bkp_tab_changes")+" ", " "+a.D.M("bkp_tab_content")+" "
	on, off := "7;36", "2"
	first, second := on, off
	if a.bkp.whole {
		first, second = off, on
	}
	room := max(w-3-cells(changes), 0)
	content = clip(content, room)
	row := "  " + a.Th.c(first, changes) + " " + a.Th.c(second, content) +
		strings.Repeat(" ", max(room-cells(content), 0))
	x := 5 // margem, borda, espaço e recuo (na prévia, somado à coluna dela)
	mid := x + cells(changes)
	return block{lines: []string{side(row)}, zones: []zone{
		{x, mid, 0, "bkptab:changes"},
		{mid + 1, mid + 1 + cells(content), 0, "bkptab:content"},
	}}
}

// textView mostra o que está guardado, com o número de cada linha.
func (a *App) textView(w int, side func(string) string) []string {
	var out []string
	add := func(code, s string) { out = append(out, side(a.Th.c(code, fill(s, w)))) }
	if len(a.bkp.text) == 0 {
		for _, l := range wrap(a.D.M("bkp_no_text"), w) {
			add("2", l)
		}
		return out
	}
	for i, s := range a.bkp.text {
		if i == maxRows {
			add("33", a.D.M("bkp_more_lines", len(a.bkp.text)-maxRows))
			break
		}
		if s == "" {
			s = " " // linha em branco também conta
		}
		head := cells(strconv.Itoa(i+1) + " ")
		for _, l := range numbered("", i+1, s, w) {
			// o número apagado, o código com cores
			code := []rune(l)
			n := min(head, len(code))
			out = append(out, side(a.Th.c("90", string(code[:n]))+a.Th.highlight(string(code[n:]))+
				strings.Repeat(" ", max(w-cells(l), 0))))
		}
	}
	return out
}

// printable troca o que mexeria no terminal: o conteúdo do arquivo é só texto na tela.
func printable(s string) string {
	s = strings.ReplaceAll(strings.TrimSuffix(s, "\r"), "\t", "  ")
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return '·'
		}
		return r
	}, s)
}

// numbered quebra a linha n em pedaços de até w colunas, com o número na frente.
func numbered(mark string, n int, s string, w int) []string {
	if n == 0 {
		return nil
	}
	head := mark + strconv.Itoa(n) + " "
	room := max(w-cells(head), 2)
	var out []string
	part := ""
	for _, r := range printable(s) {
		if cells(part+string(r)) > room {
			out = append(out, part)
			part = ""
		}
		part += string(r)
	}
	out = append(out, part)
	if len(out) > maxWraps {
		out = append(out[:maxWraps-1], "…")
	}
	for i := range out {
		if i == 0 {
			out[i] = head + out[i]
		} else {
			out[i] = strings.Repeat(" ", cells(head)) + out[i]
		}
	}
	return out
}

// diffView desenha o que mudou, com um pouco do que vem antes e depois: a cópia e o
// agora lado a lado se couber; senão, um bloco embaixo do outro, o antigo primeiro.
func (a *App) diffView(w int, side func(string) string) []string {
	var out []string
	add := func(code, s string) { out = append(out, side(a.Th.c(code, fill(s, w)))) }
	if len(a.bkp.rows) == 0 {
		for _, l := range wrap(a.D.M("bkp_no_lines"), w) {
			add("2", l)
		}
		return out
	}
	rows := app.Context(a.bkp.text, a.bkp.rows, contextLines)
	more := 0
	if len(rows) > maxRows {
		rows, more = rows[:maxRows], len(rows)-maxRows
	}
	if w >= sideBySide-10 {
		a.twoColumns(w, side, rows, &out)
	} else {
		a.oneColumn("31", "41;97", a.D.M("bkp_in_copy"), rows, func(r app.DiffRow) (string, int, string) { return "- ", r.OldN, r.Old }, w, add)
		add("2", "")
		a.oneColumn("32", "42;30", a.D.M("bkp_now"), rows, func(r app.DiffRow) (string, int, string) { return "+ ", r.NewN, r.New }, w, add)
	}
	if more > 0 {
		add("33", a.D.M("bkp_more", more))
	}
	return out
}

// oneColumn desenha um dos lados: as linhas iguais apagadas, as diferentes com fundo.
func (a *App) oneColumn(title, back, name string, rows []app.DiffRow,
	pick func(app.DiffRow) (string, int, string), w int, add func(code, s string)) {
	add("1;"+title, name)
	for _, r := range rows {
		if r.Gap {
			add("90", "  ⋯")
			continue
		}
		mark, n, text := pick(r)
		code := back
		if r.Same {
			mark, code = "  ", "2"
		}
		for _, l := range numbered(mark, n, text, w) {
			add(code, l)
		}
	}
}

func (a *App) twoColumns(w int, side func(string) string, rows []app.DiffRow, out *[]string) {
	half := (w - 3) / 2
	two := func(lc, l, rc, r string) {
		*out = append(*out, side(a.Th.c(lc, fill(l, half))+a.Th.c("90", " │ ")+a.Th.c(rc, fill(r, w-3-half))))
	}
	two("1;31", a.D.M("bkp_in_copy"), "1;32", a.D.M("bkp_now"))
	for _, r := range rows {
		if r.Gap {
			two("90", "  ⋯", "90", "  ⋯")
			continue
		}
		old, cur := numbered("", r.OldN, r.Old, half), numbered("", r.NewN, r.New, w-3-half)
		for k := range max(len(old), len(cur)) {
			lc, l, rc, rr := "2", "", "2", ""
			if k < len(old) {
				l = old[k]
				if !r.Same {
					lc = "41;97"
				}
			}
			if k < len(cur) {
				rr = cur[k]
				if !r.Same {
					rc = "42;30"
				}
			}
			two(lc, l, rc, rr)
		}
	}
}
