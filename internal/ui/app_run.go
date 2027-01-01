package ui

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"
	"time"

	"github.com/lukymew/strawdotez/internal/app"
	"github.com/lukymew/strawdotez/internal/data"
	"github.com/lukymew/strawdotez/internal/tools"
)

// AppHooks liga o menu ao resto do programa.
type AppHooks struct {
	Tools    []tools.Entry
	Hooks    *Hooks // nil: a aba Ferr. abre fora do menu
	Open     OpenFunc
	Backups  Backups
	Config   Settings
	SetEmoji func(on bool) error
	SetTheme func(id string) error
	// Apply aplica as opções escolhidas (mostra a saída); Reload relê os textos depois.
	Apply       func(changes map[string]string) error
	Reload      func() (*data.Data, error)
	Catalog     Catalog
	Colors      func() map[string]string
	ThemeColors func(id string) map[string]string
	Repo        Repo
	// Exec executa a ação escolhida no catálogo (mostrando a saída).
	Exec func(app.Choice) error
	// Quiet executa sem mostrar nada; se falhar (ou precisar perguntar), vai pelo Exec.
	Quiet     func(app.Choice) error
	Uninstall Uninstaller
	// StoreView é a escolha gravada para a Loja; SetView grava a nova.
	Stats          bool
	SetStats       func(on bool) error
	Prefetch       bool
	SetPrefetch    func(on bool) error
	SwipeScroll    map[string]bool
	SetSwipeScroll func(areas map[string]bool) error
	StoreView      string
	SetView        func(view string) error
	// Tour mostra a apresentação ao abrir; TourDone grava que já foi vista.
	Tour     bool
	TourDone func() error
}

// RunApp mostra o menu até o usuário sair. Devolve o código de saída.
func RunApp(d *data.Data, info AppInfo, th Theme, h AppHooks) int {
	fd := int(os.Stdin.Fd())
	w, rows := Size(fd)
	a := &App{D: d, Th: th, Info: info, Repo: h.Repo, Backups: h.Backups, Config: h.Config, SetEmoji: h.SetEmoji, SetTheme: h.SetTheme, TermColors: h.Colors, ThemeColors: h.ThemeColors, Catalog: h.Catalog, Uninstall: h.Uninstall, StoreView: h.StoreView, SetView: h.SetView, Stats: h.Stats, SetStats: h.SetStats, Prefetch: h.Prefetch, SetPrefetch: h.SetPrefetch, SwipeScroll: h.SwipeScroll, SetSwipeScroll: h.SetSwipeScroll}
	a.Resize(w, rows)
	a.TourDone, a.Quiet = h.TourDone, h.Quiet
	if h.Tour {
		a.openTour()
	}
	if a.Prefetch {
		a.prefetchStatus()
	}
	if h.Hooks != nil {
		a.InstalledAll = h.Hooks.InstalledAll
		a.NewTools = func() *Model { return newToolsModel(h.Tools, *h.Hooks, a.W, a.bodyHeight()) }
	}
	var pause func() bool
	var paused *Model
	for {
		files := keyboardPause(&a.files.keyboard, time.Now)
		act, err := loop(fd,
			func(w, h int) bool {
				if w == a.W && h == a.H {
					return false
				}
				a.Resize(w, h)
				return true
			},
			a.View,
			a.Update,
			func() bool {
				if isFiles(a.ID()) { // busca do Status e do Ger.
					return files()
				}
				if !a.inTools() { // a outra caixa de texto é a da Loja
					return true
				}
				if paused != a.Tools {
					paused, pause = a.Tools, keyboardPause(&a.Tools.Keyboard, time.Now)
				}
				return pause()
			},
			func() string { return a.Th.screenColor() })
		if err != nil {
			fmt.Fprintln(os.Stderr, "straw:", err)
			return 1
		}
		a.dropPrefetch()
		switch act {
		case ActInstall:
			pk := a.Tools.MarkedList()
			fmt.Println(d.M("installing", strings.Join(pk, " ")))
			if err := h.Hooks.Install(pk); err != nil {
				fmt.Println(d.M("failed"), err)
			} else {
				fmt.Println(d.M("done"))
			}
			fmt.Print(d.M("continue") + " ")
			var b [1]byte
			syscall.Read(fd, b[:])
			a.Tools = nil
			a.show(a.Tab)
		case ActApply:
			fmt.Println(d.M("cfg_applying"))
			if err := h.Apply(a.Changes); err != nil {
				msg := "cfg_noapply"
				if errors.Is(err, app.ErrReverted) {
					msg = "cfg_reverted"
				}
				fmt.Println(d.M(msg))
				fmt.Println(err)
			} else {
				fmt.Println(d.M("cfg_restart"))
			}
			fmt.Print(d.M("continue") + " ")
			var b [1]byte
			syscall.Read(fd, b[:])
			if nd, err := h.Reload(); err == nil {
				d, a.D = nd, nd // o idioma pode ter mudado
			}
		case ActRun:
			if err := h.Exec(a.Run); err != nil {
				fmt.Println(d.M("failed"), err)
			}
			fmt.Print("\n" + d.M("continue") + " ")
			var b [1]byte
			syscall.Read(fd, b[:])
			if nd, err := h.Reload(); err == nil {
				d, a.D = nd, nd
			}
			a.Tools = nil // pode ter instalado algo
			a.reload()
		case ActUninstall:
			if err := h.Uninstall.Remove(); err != nil {
				fmt.Println(d.M("failed"), err)
				return 1
			}
			fmt.Println(d.M("rm_done"))
			return 0
		case ActOpen:
			if err := h.Open(a.Open); err != nil {
				fmt.Fprintln(os.Stderr, "straw:", err)
			}
			a.reload() // continua na tela de onde saiu
			if nd, err := h.Reload(); err == nil {
				d, a.D = nd, nd // atualizar e aplicar podem trocar os textos
			}
		default:
			return 0
		}
		a.read = readCache{} // a ação pode ter mudado os arquivos
		a.Resize(Size(fd))
	}
}
