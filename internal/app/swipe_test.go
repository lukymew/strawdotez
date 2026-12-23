package app

import "testing"

func TestArrastarGravado(t *testing.T) {
	home := t.TempDir()
	if got := SwipeScroll(home); !got["backup"] || got["store"] {
		t.Fatalf("padrão: só o Backup rola: %v", got)
	}
	if err := SetSwipeScroll(home, map[string]bool{"store": true, "backup": false}); err != nil {
		t.Fatal(err)
	}
	if got := SwipeScroll(home); !got["store"] || got["backup"] {
		t.Fatalf("devia lembrar a escolha: %v", got)
	}
}
