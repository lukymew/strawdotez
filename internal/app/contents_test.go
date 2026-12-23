package app

import "testing"

func TestContaLinhas(t *testing.T) {
	for _, c := range []struct {
		e    entry
		want int
	}{
		{entry{data: []byte("a\nb\n")}, 2},
		{entry{data: []byte("a\nb")}, 2},
		{entry{}, 0},
		{entry{data: []byte{0, 1, 2}}, -1},
		{entry{link: "alvo"}, -1},
	} {
		if got := countLines(c.e); got != c.want {
			t.Fatalf("%q: %d, esperava %d", c.e.data, got, c.want)
		}
	}
}
