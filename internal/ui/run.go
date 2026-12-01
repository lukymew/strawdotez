package ui

import (
	"fmt"
	"os"
	"strings"
	"syscall"

	"github.com/lukymew/strawdotez/internal/data"
	"github.com/lukymew/strawdotez/internal/tools"
)

// Hooks isola o que toca o sistema.
type Hooks struct {
	Installed func(pkg string) bool
	Install   func(pkgs []string) error
	Search    func(query string) []tools.Entry // procura no repositório (nil desliga)
}

// Run abre a interface. Devolve o código de saída.
func Run(d *data.Data, all []tools.Entry, th Theme, h Hooks) int {
	fd := int(os.Stdin.Fd())
	inst := func() map[string]bool {
		m := map[string]bool{}
		for _, e := range all {
			if h.Installed(e.Pkg) {
				m[e.Pkg] = true
			}
		}
		return m
	}
	newModel := func(w, rows int) *Model {
		m := New(all, inst(), w, rows)
		m.Search, m.IsInst = h.Search, h.Installed
		return m
	}
	w, rows := Size(fd)
	m := newModel(w, rows)
	for {
		act, err := screen(fd, m, d, th)
		if err != nil {
			fmt.Fprintln(os.Stderr, "straw-ui:", err)
			return 1
		}
		if act == ActQuit {
			return 0
		}
		pk := m.MarkedList()
		fmt.Println(d.M("installing", strings.Join(pk, " ")))
		if err := h.Install(pk); err != nil {
			fmt.Println(d.M("failed"), err)
		} else {
			fmt.Println(d.M("done"))
		}
		fmt.Print(d.M("continue") + " ")
		var b [1]byte
		syscall.Read(fd, b[:])
		fmt.Println()
		w, rows = Size(fd)
		m = newModel(w, rows)
	}
}

// screen mostra a tela de tools até o usuário sair ou pedir a instalação.
func screen(fd int, m *Model, d *data.Data, th Theme) (Action, error) {
	return loop(fd,
		func(w, h int) bool {
			if w == m.W && h == m.H {
				return false
			}
			m.W, m.H = w, h
			m.clamp(len(m.Visible()))
			return true
		},
		func() string { return View(m, d, th) },
		m.Update)
}

// OpenFunc é chamada quando o usuário escolhe um item da tela inicial (tools, profiles, ...).
// O terminal já voltou ao modo normal quando ele roda.
type OpenFunc func(item string) error

// RunHome abre a tela inicial e fica nela até o usuário sair. Devolve o código de saída.
func RunHome(d *data.Data, env string, th Theme, open OpenFunc) int {
	fd := int(os.Stdin.Fd())
	for {
		w, rows := Size(fd)
		m := NewHome(env, w, rows)
		act, err := loop(fd,
			func(w, h int) bool {
				if w == m.W && h == m.H {
					return false
				}
				m.W, m.H = w, h
				return true
			},
			func() string { return ViewHome(m, d, th) },
			m.Update)
		if err != nil {
			fmt.Fprintln(os.Stderr, "straw:", err)
			return 1
		}
		if act != ActOpen {
			return 0
		}
		if err := open(m.Chosen()); err != nil {
			fmt.Fprintln(os.Stderr, "straw:", err)
		}
	}
}

// loop é o laço de terminal comum às telas: modo raw, tela alternativa, desenho e teclas.
// resize recebe o tamanho atual e diz se a tela precisa ser redesenhada.
// O defer garante que o terminal volta ao normal mesmo se houver um pânico.
func loop(fd int, resize func(w, h int) bool, render func() string, update func(Key) Action) (act Action, err error) {
	old, err := MakeRaw(fd)
	if err != nil {
		return ActQuit, err
	}
	fmt.Print("\x1b[?1049h\x1b[?25l") // tela alternativa e cursor escondido
	defer func() {
		fmt.Print("\x1b[?25h\x1b[?1049l")
		Restore(fd, old)
	}()

	buf := make([]byte, 64)
	draw := true
	for {
		w, h := Size(fd)
		if resize(w, h) {
			draw = true
		}
		if draw {
			fmt.Print("\x1b[H\x1b[2J" + strings.ReplaceAll(render(), "\n", "\r\n"))
			draw = false
		}
		n, rerr := syscall.Read(fd, buf)
		if rerr == syscall.EINTR || (rerr == nil && n == 0) {
			continue // tempo limite sem tecla: volta a checar o tamanho
		}
		if rerr != nil {
			return ActQuit, nil
		}
		for _, k := range ParseKeys(buf[:n]) {
			if a := update(k); a != ActNone {
				return a, nil
			}
		}
		draw = true
	}
}
