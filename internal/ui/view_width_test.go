package ui

import "testing"

func TestSimbolosDeUmaColuna(t *testing.T) {
	for _, r := range "✔✖✘↺●▸" {
		if runeCells(r) != 1 {
			t.Errorf("%c deveria ocupar uma coluna", r)
		}
	}
}
