package ui

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"time"

	"github.com/lukymew/strawdotez/internal/data"
	"github.com/lukymew/strawdotez/internal/tools"
)

// Hooks isola o que toca o sistema.
type Hooks struct {
	Installed func(pkg string) bool
	// InstalledAll responde por todos os pacotes de uma vez.
	InstalledAll func(pkgs []string) map[string]bool
	Install      func(pkgs []string) error
	Search       func(query string) []tools.Entry // procura no repositório (nil desliga)
}

// Run abre a interface. Devolve o código de saída.
func Run(d *data.Data, all []tools.Entry, th Theme, h Hooks) int {
	fd := int(os.Stdin.Fd())
	newModel := func(w, rows int) *Model { return newToolsModel(all, h, w, rows) }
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

// newToolsModel monta a lista de ferramentas, perguntando o que já está instalado.
func newToolsModel(all []tools.Entry, h Hooks, w, rows int) *Model {
	pkgs := make([]string, len(all))
	for i, e := range all {
		pkgs[i] = e.Pkg
	}
	m := New(all, h.InstalledAll(pkgs), w, rows)
	m.Search, m.IsInst = h.Search, h.Installed
	return m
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
		m.Update,
		keyboardPause(m, time.Now),
		th.screenColor)
}

// OpenFunc é chamada quando o usuário escolhe um item da tela inicial (tools, profiles, ...).
// O terminal já voltou ao modo normal quando ele roda.
type OpenFunc func(item string) error

// keyboardPause desliga o toque por um instante depois do toque na busca, o bastante
// para o Android abrir o teclado, e religa sozinho.
func keyboardPause(m *Model, now func() time.Time) func() bool {
	var since time.Time
	return func() bool {
		if m.Keyboard && since.IsZero() {
			since = now()
		}
		if m.Keyboard && now().Sub(since) < time.Second {
			return false
		}
		m.Keyboard, since = false, time.Time{}
		return true
	}
}

// Liga e desliga o aviso de toques do terminal (cliques e rolagem, formato SGR).
const (
	mouseOn  = "\x1b[?1000h\x1b[?1006h"
	mouseOff = "\x1b[?1006l\x1b[?1000l"
)

// frame monta só o que mudou desde o desenho anterior (prev), para não piscar nem
// gastar bateria à toa. prev vazio redesenha tudo (primeira vez ou tamanho novo).
// Nada é apagado antes de escrever: o resto da linha é limpo depois do texto.
func frame(view, prev string, wipe bool, w, height int) string {
	var b strings.Builder
	if wipe {
		b.WriteString("\x1b[2J")
	}
	lines := strings.Split(view, "\n")
	var old []string
	if prev != "" {
		old = strings.Split(prev, "\n")
	}
	for i, l := range lines {
		if i < len(old) && old[i] == l {
			continue
		}
		fmt.Fprintf(&b, "\x1b[%d;1H%s", i+1, l)
		// com a linha cheia o cursor fica na última coluna, e limpar apagaria a letra dela
		if cells(ansi.ReplaceAllString(l, "")) < w {
			b.WriteString("\x1b[K")
		}
	}
	if len(lines) < height && (prev == "" || len(old) > len(lines)) {
		fmt.Fprintf(&b, "\x1b[%d;1H\x1b[J", len(lines)+1) // apaga o que sobrou abaixo
	}
	// cursor no alto: quando o teclado abre, o Termux descarta primeiro as linhas
	// vazias abaixo dele, e o desenho é empurrado menos para cima
	if b.Len() > 0 {
		b.WriteString("\x1b[H")
	}
	return b.String()
}

// loop é o laço de terminal comum às telas: modo raw, tela alternativa, desenho e teclas.
// resize recebe o tamanho atual e diz se a tela precisa ser redesenhada.
// O defer garante que o terminal volta ao normal mesmo se houver um pânico.
func loop(fd int, resize func(w, h int) bool, render func() string, update func(Key) Action, touch func() bool, color func() string) (act Action, err error) {
	old, err := MakeRaw(fd)
	if err != nil {
		return ActQuit, err
	}
	fmt.Print("\x1b[?1049h\x1b[?25l") // tela alternativa e cursor escondido
	defer func() {
		fmt.Print(mouseOff + screenReset + "\x1b[?25h\x1b[?1049l")
		Restore(fd, old)
	}()

	wt, err := newWaiter(fd) // antes do 1º Size, para não perder um tamanho novo
	if err != nil {
		return ActQuit, err
	}
	defer wt.close()

	buf := make([]byte, 1024)
	var pending []byte // sequência de mouse ainda incompleta
	draw, wipe, mouseActive := true, true, false
	var shown string   // o que está na tela agora
	var painted string // fundo pedido ao terminal (o tema pode mudar no menu)
	var sw, sh int
	allowMouse := os.Getenv("STRAW_NO_MOUSE") != "1"
	for {
		w, h := Size(fd)
		if resize(w, h) {
			draw = true
		}
		if want := allowMouse && touch(); want != mouseActive {
			if mouseActive = want; want {
				fmt.Print(mouseOn)
			} else {
				fmt.Print(mouseOff)
			}
		}
		if draw {
			if w != sw || h != sh {
				shown, sw, sh = "", w, h
			}
			if c := color(); c != painted {
				fmt.Print(c)
				painted = c
			}
			view := render()
			fmt.Print(frame(view, shown, wipe, w, h))
			shown, draw, wipe = view, false, false
		}
		var limit time.Duration // sem prazo: parado, não gasta nada
		if allowMouse && !mouseActive {
			limit = 100 * time.Millisecond // o toque está em pausa e precisa voltar sozinho
		}
		key, werr := wt.wait(limit)
		if werr != nil {
			return ActQuit, nil
		}
		if !key {
			draw = false
			continue // tamanho novo ou fim do prazo: volta ao topo
		}
		n, rerr := syscall.Read(fd, buf)
		if rerr == syscall.EINTR {
			continue
		}
		if rerr != nil || n == 0 { // terminal fechado
			return ActQuit, nil
		}
		ready, rest := splitPartial(append(pending, buf[:n]...))
		pending = append([]byte(nil), rest...)
		for _, k := range ParseKeys(ready) {
			if a := update(k); a != ActNone {
				return a, nil
			}
		}
		draw = true
	}
}
