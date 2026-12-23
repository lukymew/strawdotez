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
