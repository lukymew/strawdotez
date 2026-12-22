package ui

import "strings"

// Peças visuais do protótipo: caixas com borda arredondada e título.

// center centraliza s em w colunas.
func center(s string, w int) string {
	s = clip(s, w)
	left := max(w-cells(s), 0) / 2
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", max(w-cells(s)-left, 0))
}

func fill(s string, w int) string {
	s = clip(s, w)
	return s + strings.Repeat(" ", max(w-cells(s), 0))
}

// pair é uma linha "nome ........ valor" de w colunas.
func (t Theme) pair(w int, name, value string) string {
	name = clip(name, w)
	value = clip(value, max(w-cells(name)-1, 0))
	return t.c("2", name) + strings.Repeat(" ", max(w-cells(name)-cells(value), 0)) + t.c("37", value)
}
