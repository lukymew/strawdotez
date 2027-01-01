package pm

import (
	"testing"

	"github.com/lukymew/strawdotez/internal/data"
)

func TestLabel(t *testing.T) {
	for env, want := range map[string]string{
		"termux": "pkg install",
		"apt":    "apt install",
		"apk":    "apk add",
		"":       "pkg install",
	} {
		if got := Label(env); got != want {
			t.Errorf("Label(%q): veio %q, esperava %q", env, got, want)
		}
	}
}

// Do alvo gravado no straw.json ao texto que a Loja mostra: o erro antigo estava entre os dois.
func TestLabelFromTarget(t *testing.T) {
	noEnv := func(string) string { return "" }
	for target, want := range map[string]string{"debian": "apt install", "alpine": "apk add", "termux": "pkg install"} {
		env := (&data.Data{Target: target}).Env(noEnv)
		if got := Label(env.Key); got != want {
			t.Errorf("%s (chave %q): veio %q, esperava %q", target, env.Key, got, want)
		}
	}
}
