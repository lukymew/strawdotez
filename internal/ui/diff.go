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
	if f.State == app.Changed {
		p.rows, err = a.Backups.Diff(p.shown, f.Name)
	}
	if err == nil {
		p.text, err = a.Backups.Lines(p.shown, f.Name)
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
	x := 5 // margem, borda, espaço e recuo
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
		for _, l := range numbered("", i+1, s, w) {
			add("37", l)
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

// diffView desenha as diferenças dentro da caixa da cópia: uma embaixo da outra na
// tela estreita, lado a lado na larga.
func (a *App) diffView(w int, side func(string) string) []string {
	var out []string
	add := func(code, s string) { out = append(out, side(a.Th.c(code, fill(s, w)))) }
	if len(a.bkp.rows) == 0 {
		for _, l := range wrap(a.D.M("bkp_no_lines"), w) {
			add("2", l)
		}
		return out
	}
	wide := a.W >= sideBySide
	half := (w - 3) / 2
	two := func(lc, l, rc, r string) {
		out = append(out, side(a.Th.c(lc, fill(l, half))+a.Th.c("90", " │ ")+a.Th.c(rc, fill(r, w-3-half))))
	}
	if wide {
		two("1", a.D.M("bkp_in_copy"), "1", a.D.M("bkp_now"))
	} else {
		add("31", "- "+a.D.M("bkp_in_copy"))
		add("32", "+ "+a.D.M("bkp_now"))
	}
	for i, r := range a.bkp.rows {
		if i == maxRows {
			add("33", a.D.M("bkp_more", len(a.bkp.rows)-maxRows))
			break
		}
		if !wide {
			for _, l := range numbered("- ", r.OldN, r.Old, w) {
				add("31", l)
			}
			for _, l := range numbered("+ ", r.NewN, r.New, w) {
				add("32", l)
			}
			continue
		}
		old, cur := numbered("", r.OldN, r.Old, half), numbered("", r.NewN, r.New, w-3-half)
		for k := range max(len(old), len(cur)) {
			var l, rr string
			if k < len(old) {
				l = old[k]
			}
			if k < len(cur) {
				rr = cur[k]
			}
			two("31", l, "32", rr)
		}
	}
	return out
}
