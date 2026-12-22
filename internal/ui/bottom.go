package ui

import (
	"fmt"
	"strings"

	"github.com/lukymew/strawdotez/internal/tools"
)

// Lista "de baixo para cima" (celular em pé): a busca e os botões ficam no fim da
// tela e o primeiro item logo acima deles. Quando o teclado abre, o Termux empurra
// a tela para cima e o que importa já está no lugar certo.

// bottomRows são as linhas da lista, de cima para baixo, sempre Rows() linhas.
func (m *Model) bottomRows(vis []tools.Entry) []listRow {
	rows := m.Rows()
	var up []listRow // de baixo para cima
	for i := m.Offset; i < len(vis) && len(up) < rows; i++ {
		up = append(up, listRow{i, i})
		if (i+1 == len(vis) || vis[i+1].Group != vis[i].Group) && len(up) < rows {
			up = append(up, listRow{-1, i}) // o título fica acima do seu grupo
		}
	}
	out := make([]listRow, rows)
	for i := range out {
		out[i] = listRow{item: blankRow}
	}
	for i, r := range up {
		out[rows-1-i] = r
	}
	return out
}

// blankRow marca uma linha vazia da lista.
const blankRow = -2

// flip inverte cima e baixo, porque o começo da lista está embaixo.
func flip(k KeyKind) KeyKind {
	for _, p := range [][2]KeyKind{{KUp, KDown}, {KPgUp, KPgDn}, {KWheelUp, KWheelDown}} {
		switch k {
		case p[0]:
			return p[1]
		case p[1]:
			return p[0]
		}
	}
	return k
}

// searchLine é a linha da busca, com a contagem à direita.
func (m *Model) searchLine(th Theme, w int) string {
	count := fmt.Sprintf("%d/%d", len(m.Visible()), len(m.All))
	query := clip(string(m.Query), max(w-cells(count)-8, 0))
	left := " " + th.c("33", "🔎 ") + query + th.c("7", " ")
	pad := max(w-cells(plain(left))-cells(count)-1, 1)
	return left + strings.Repeat(" ", pad) + th.c("2", count)
}

func plain(s string) string { return ansi.ReplaceAllString(s, "") }
