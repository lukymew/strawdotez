package ui

import (
	"path"
	"slices"
	"strings"

	"github.com/lukymew/strawdotez/internal/app"
)

// As abas Status, Ger. e Fonte: listas de arquivos do chezmoi. No Status também se
// marcam arquivos para aplicar só eles.

// Repo é de onde vêm os arquivos (feito por app.Repo).
type Repo interface {
	Status() ([]app.File, error)
	Managed() ([]app.File, error)
	Source() ([]app.File, error)
	Diff(path string) (string, error)
	Content(path string) (string, error)
	SourceContent(path string) (string, error)
	Unmanaged() ([]app.File, error)
	Current(path string) (string, error)
	CanReAdd(path string) bool
	ReAdd(path string) error
	Add(path string) error
}

type filesPane struct {
	list     []app.File
	err      string
	folder   string // pasta aberta na aba Ger.
	open     string // título do detalhe aberto ("" = a lista)
	text     []string
	cursor   int
	peek     int             // rolagem do arquivo na coluna da direita
	followed string          // linha da lista que a coluna da direita está mostrando
	marked   map[string]bool // Status: o que aplicar
	ask      []string        // arquivos esperando resposta antes de aplicar
	take     []string        // o que já pode ser aplicado

	file       string // arquivo do detalhe aberto
	keep       string // o que dá para fazer com ele: "readd", "add" ou nada
	note       string // resultado ou explicação no detalhe
	picking    bool   // Ger.: escolhendo um arquivo para adicionar
	candidates []app.File
}

func isFiles(id string) bool {
	return id == "status" || id == "managed" || id == "source"
}

// loadFiles lê a lista da aba, uma vez ao entrar.
func (a *App) loadFiles() {
	a.files = filesPane{marked: map[string]bool{}}
	if a.Repo == nil {
		return
	}
	if list, ok := a.lists[a.ID()]; ok {
		a.files.list = list
		return
	}
	var err error
	switch a.ID() {
	case "status":
		a.files.list, err = a.status()
	case "source":
		a.files.list, err = a.Repo.Source()
	default:
		a.files.list, err = a.Repo.Managed()
	}
	if err != nil {
		a.files.err = err.Error()
		return
	}
	if a.lists == nil {
		a.lists = map[string][]app.File{}
	}
	a.lists[a.ID()] = a.files.list
}

// fileList diz se a tela é uma lista de arquivos (e não o conteúdo de um).
func (a *App) fileList() bool { return isFiles(a.ID()) && a.sub == "" && a.files.open == "" }

// pathIcon marca pastas e arquivos; com os emojis desligados não sobra sinal nenhum.
func (t Theme) pathIcon(folder bool) string {
	if folder {
		return t.label("📁 ")
	}
	return t.label("📄 ")
}

type fileRow struct {
	id, title, desc string
}

// folderOf é o grupo de um arquivo na aba Ger.
func folderOf(p string) string {
	parts := strings.Split(p, "/")
	switch {
	case len(parts) == 1:
		return "~/"
	case parts[0] == ".config" && len(parts) > 2:
		return "~/.config/" + parts[1]
	}
	return "~/" + parts[0]
}

func (a *App) fileRows() []fileRow {
	f := &a.files
	var out []fileRow
	switch a.ID() {
	case "status":
		for _, x := range f.list {
			check := "○  "
			if f.marked[x.Path] {
				check = "●  "
			}
			out = append(out, fileRow{"file:" + x.Path, check + "~/" + x.Path, a.D.M("changed") + " (" + x.Note + ")"})
		}
	case "source":
		for _, x := range f.list {
			out = append(out, fileRow{"file:" + x.Path, "▦ " + x.Path, ""})
		}
	case "managed":
		if f.picking {
			for _, x := range f.candidates {
				out = append(out, fileRow{"new:" + x.Path, "~/" + x.Path, ""})
			}
			break
		}
		if f.folder != "" {
			for _, x := range f.list {
				if folderOf(x.Path) == f.folder {
					out = append(out, fileRow{"file:" + x.Path, a.Th.pathIcon(false) + path.Base(x.Path), "~/" + x.Path})
				}
			}
			break
		}
		count := map[string]int{}
		var names []string
		for _, x := range f.list {
			d := folderOf(x.Path)
			if count[d] == 0 {
				names = append(names, d)
			}
			count[d]++
		}
		slices.Sort(names)
		out = append(out, fileRow{"pick:", "➕ " + a.D.M("add_file"), a.D.M("add_file_desc")})
		for _, d := range names {
			out = append(out, fileRow{"dir:" + d, a.Th.pathIcon(true) + d, a.D.M("files_n", count[d])})
		}
	}
	return out
}

// marked são os arquivos marcados no Status, na ordem da lista.
func (a *App) marked() []string {
	var out []string
	for _, x := range a.files.list {
		if a.files.marked[x.Path] {
			out = append(out, x.Path)
		}
	}
	return out
}

func (a *App) viewFiles(top int) []string {
	if a.splitFiles() {
		return a.viewFilesSplit(top)
	}
	p := &page{}
	if a.files.open != "" {
		a.viewDetail(p)
		return a.window(p, top)
	}
	a.fileListPage(p)
	return a.window(p, top)
}

// fileListPage monta a lista da aba.
func (a *App) fileListPage(p *page) {
	f := &a.files
	a.gitButtons(p)
	switch a.ID() {
	case "managed":
		where := f.folder
		if where == "" {
			where = a.D.M("by_folder")
		}
		if f.picking {
			a.hint(p, a.D.M("add_hint"))
		} else {
			a.hint(p, a.Th.pathIcon(true)+where)
		}
	}
	rows := a.fileRows()
	// com algo marcado, os botões ficam no alto: não é preciso descer a lista
	if n := len(a.marked()); a.ID() == "status" && n > 0 && len(a.files.ask) == 0 {
		apply := "🔄 " + a.D.M("menu_apply")
		if a.confirm == "syncapply" {
			apply = a.D.M("confirm_btn")
		}
		a.buttons(p, button{"syncdiff", "👁 " + a.D.M("preview", n), "36"}, button{"syncapply", apply, "32"})
	}
	for i, r := range rows {
		text := []string{r.title}
		if r.desc != "" && a.H >= 16 {
			text = append(text, r.desc)
		}
		a.card(p, r.id, i == f.cursor, text...)
		if path, ok := strings.CutPrefix(r.id, "file:"); ok && a.ID() == "status" {
			markZones(&p.blocks[len(p.blocks)-1], path)
		}
	}
	switch {
	case f.err != "":
		a.hint(p, f.err)
	case len(rows) == 0:
		a.hint(p, a.D.M("nothing_"+a.ID()))
	}
}

// markZones faz do começo da caixa (onde fica a bolinha) um toque que só marca.
func markZones(b *block, path string) {
	var zones []zone
	for _, z := range b.zones {
		mark, rest := z, z
		mark.x1, mark.id = z.x0+markWidth, "mark:"+path
		rest.x0 = mark.x1
		zones = append(zones, mark, rest)
	}
	b.zones = zones
}

// markWidth: colunas que marcam, o bastante para um dedo.
const markWidth = 5

func (a *App) filesTap(id string) Action {
	f := &a.files
	kind, arg, _ := strings.Cut(id, ":")
	confirm := a.confirm
	if kind != "syncapply" {
		a.confirm = ""
	}
	if a.splitFiles() { // o toque não move a lista, e o destaque vai para o que foi tocado
		a.free = true
		for i, r := range a.fileRows() {
			if r.id == id {
				f.cursor = i
			}
		}
	}
	switch kind {
	case "over", "skip", "overall", "askno":
		return a.answer(kind)
	}
	if len(f.ask) > 0 { // tocar em outra coisa desiste da pergunta
		a.closeAsk()
	}
	switch kind {
	case "dir":
		f.folder, f.cursor, a.scroll = arg, 0, 0
	case "file", "new":
		a.openRow(kind, arg)
		f.followed = id
	case "git":
		a.gitOpen(arg)
	case "pick":
		a.pickFiles()
		f.followed = ""
	case "keep":
		a.confirm = confirm
		a.keep()
	case "keepno":
		if a.splitFiles() {
			f.peek = 0
		} else {
			a.scroll = 0
		}
	case "mark":
		f.marked[arg] = !f.marked[arg]
		f.cursor = slices.IndexFunc(f.list, func(x app.File) bool { return x.Path == arg })
		a.confirm, a.free = "", true
	case "syncdiff":
		var all []string
		for _, m := range a.marked() {
			d, err := a.Repo.Diff(m)
			if err != nil {
				d = err.Error()
			}
			all = append(all, d)
		}
		if len(all) > 0 {
			text := strings.Join(all, "\n")
			if strings.TrimSpace(text) == "" {
				text = a.D.M("verify_ok")
			}
			a.showText(a.D.M("preview_title"), text, nil)
		}
	case "syncapply":
		files := a.marked()
		switch {
		case len(files) == 0:
		case a.confirm != "syncapply":
			a.confirm = "syncapply"
		default:
			a.confirm = ""
			return a.applyMarked(files)
		}
	}
	return ActNone
}

// openRow abre um arquivo da lista: o gerenciado ou um que dá para adicionar.
func (a *App) openRow(kind, arg string) {
	f := &a.files
	var text string
	var err error
	switch {
	case kind == "new":
		text, err = a.Repo.Current(arg)
	case a.ID() == "status":
		text, err = a.Repo.Diff(arg)
	case a.ID() == "source":
		text, err = a.Repo.SourceContent(arg)
	default:
		text, err = a.Repo.Content(arg)
	}
	a.showText(arg, text, err)
	f.file, f.keep, f.note = arg, "", ""
	switch {
	case kind == "new":
		f.keep = "add"
	case a.ID() == "status" && err == nil:
		if a.Repo.CanReAdd(arg) {
			f.keep = "readd"
		} else {
			f.note = a.D.M("readd_no")
		}
	}
}

// filesBack fecha o detalhe ou a pasta; false se já está na lista.
func (a *App) filesBack() bool {
	f := &a.files
	switch {
	// em duas colunas o arquivo acompanha o destaque: voltar só fecha o resultado do git
	case f.open != "" && (!a.splitFiles() || strings.HasPrefix(f.open, "git ")):
		f.open, f.text = "", nil
		if !a.splitFiles() {
			f.cursor, a.scroll = 0, 0
		}
		a.confirm = ""
		if f.keep == "" && f.note != "" && a.ID() != "source" {
			a.loadFiles() // pode ter mudado: relê
		}
		f.file, f.keep, f.note = "", "", ""
		if a.ID() == "source" && a.lists == nil {
			a.loadFiles() // baixou ou salvou: relê a fonte
		}
	case f.picking:
		f.picking, f.cursor, a.scroll = false, 0, 0
	case f.folder != "":
		f.folder, f.cursor, a.scroll = "", 0, 0
	default:
		return false
	}
	return true
}

func (a *App) filesKey(k Key) Action {
	if a.splitFiles() {
		return a.splitKey(k)
	}
	f := &a.files
	n := len(f.text)
	rows := a.fileRows()
	if f.open == "" {
		n = len(rows)
	}
	switch k.Kind {
	case KWheelUp, KWheelDown:
		a.swipe(&f.cursor, n, k)
	case KUp:
		f.cursor = max(f.cursor-1, 0)
	case KDown, KTab:
		f.cursor = min(f.cursor+1, max(n-1, 0))
	case KEnter, KSpace:
		if k.Kind == KSpace && a.ID() == "status" && f.open == "" && f.cursor < len(rows) {
			return a.filesTap(markID(rows[f.cursor].id))
		}
		if f.open == "" && f.cursor < len(rows) {
			return a.filesTap(rows[f.cursor].id)
		}
		if f.open != "" && f.keep != "" {
			return a.filesTap("keep:")
		}
	case KRune:
		if a.ID() == "status" && k.R == 'a' {
			return a.filesTap("syncapply")
		}
		if a.ID() == "status" && k.R == 'd' {
			return a.filesTap("syncdiff")
		}
	}
	return ActNone
}

// markID troca o id de abrir pelo de marcar.
func markID(id string) string { return "mark:" + strings.TrimPrefix(id, "file:") }
