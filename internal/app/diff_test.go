package app

import (
	"reflect"
	"testing"
)

func TestDiffSoAsDiferencas(t *testing.T) {
	got := diffLines([]string{"a", "b", "c", "d"}, []string{"a", "B", "c", "d", "e"})
	want := []DiffRow{{OldN: 2, NewN: 2, Old: "b", New: "B"}, {NewN: 5, New: "e"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("diferenças: %+v", got)
	}
	if got := diffLines([]string{"x", "y"}, []string{"y"}); !reflect.DeepEqual(got, []DiffRow{{OldN: 1, Old: "x"}}) {
		t.Fatalf("linha apagada: %+v", got)
	}
}

func TestContexto(t *testing.T) {
	old := []string{"1", "2", "3", "4", "5", "6", "7", "8", "9"}
	cur := []string{"1", "2", "3", "4", "X", "6", "7", "8", "9"}
	got := Context(old, diffLines(old, cur), 2)
	var s string
	for _, r := range got {
		switch {
		case r.Gap:
			s += "|"
		case r.Same:
			s += r.Old
		default:
			s += "[" + r.Old + r.New + "]"
		}
	}
	if s != "|34[5X]67|" {
		t.Fatal(s)
	}
}
