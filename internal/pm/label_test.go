package pm

import (
	"errors"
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

// Do /etc/os-release ao texto que a Loja mostra: o erro antigo estava entre os dois.
func TestLabelFromOSRelease(t *testing.T) {
	noEnv := func(string) string { return "" }
	for _, c := range []struct{ name, osRelease, want string }{
		{"debian", "PRETTY_NAME=\"Debian GNU/Linux 12 (bookworm)\"\nID=debian\n", "apt install"},
		{"ubuntu", "ID=ubuntu\nID_LIKE=debian\n", "apt install"},
		{"alpine", "ID=alpine\nVERSION_ID=3.20.0\n", "apk add"},
	} {
		env := data.DetectEnv(noEnv, func(path string) ([]byte, error) {
			if path != "/etc/os-release" {
				return nil, errors.New("sem arquivo")
			}
			return []byte(c.osRelease), nil
		})
		if got := Label(env.Key); got != c.want {
			t.Errorf("%s (chave %q): veio %q, esperava %q", c.name, env.Key, got, c.want)
		}
	}
}
