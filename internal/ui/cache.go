package ui

import (
	"time"

	"github.com/lukymew/strawdotez/internal/app"
)

// readCache guarda o que a tela lê dos arquivos. Desenhar acontece a cada toque, então
// cada coisa é lida uma vez; o cache é zerado ao entrar numa aba e depois de cada ação.
type readCache struct {
	values  map[string]string
	options map[string][]app.Option
	colors  map[string]string
	backup  *time.Time // zero: não há cópia
}

// setting é o valor gravado de uma opção.
func (a *App) setting(key string) string {
	v, ok := a.read.values[key]
	if !ok {
		v = a.Config.Get(key)
		if a.read.values == nil {
			a.read.values = map[string]string{}
		}
		a.read.values[key] = v
	}
	return v
}

// options são os valores aceitos por uma opção.
func (a *App) options(key string) []app.Option {
	v, ok := a.read.options[key]
	if !ok {
		v = a.Config.Options(key)
		if a.read.options == nil {
			a.read.options = map[string][]app.Option{}
		}
		a.read.options[key] = v
	}
	return v
}

// termColors são as cores do Termux, para a prévia.
func (a *App) termColors() map[string]string {
	if a.read.colors == nil {
		a.read.colors = a.TermColors()
		if a.read.colors == nil {
			a.read.colors = map[string]string{}
		}
	}
	return a.read.colors
}

// lastBackup é a data da cópia mais nova (falso se não houver).
func (a *App) lastBackup() (time.Time, bool) {
	if a.read.backup == nil {
		when := time.Time{}
		if list, err := a.Backups.List(); err == nil && len(list) > 0 {
			when = list[0].When
		}
		a.read.backup = &when
	}
	return *a.read.backup, !a.read.backup.IsZero()
}
