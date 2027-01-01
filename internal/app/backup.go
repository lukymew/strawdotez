// Package app tem as ações que mudam arquivos. A tela só chama este pacote.
package app

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/lukymew/strawdotez/internal/proc"
)

// Keep é quantos backups ficam guardados; os mais antigos são apagados.
const Keep = 10

const (
	suffix = ".tar.gz"
	stamp  = "20060102-150405.000"
	// configFile guarda as escolhas do straw config; o chezmoi não o lista como gerenciado.
	configFile = ".config/chezmoi/chezmoi.toml"
)

// Backups guarda e restaura os dotfiles.
type Backups struct {
	Home  string
	Dir   string
	Files func() ([]string, error) // caminhos relativos ao Home
	Now   func() time.Time

	stamp string // última cópia lida para mostrar (ver opened)
	last  []entry
}

// Backup é uma cópia guardada.
type Backup struct {
	ID    string
	When  time.Time
	Files int
	sum   string
}

// NewBackups usa os arquivos que o chezmoi gerencia.
func NewBackups(home string) *Backups {
	return &Backups{
		Home:  home,
		Dir:   filepath.Join(home, ".local", "share", "strawdotez", "backups"),
		Files: managed,
		Now:   time.Now,
	}
}

func managed() ([]string, error) {
	out, err := proc.Command("chezmoi", "managed", "--include=files,symlinks", "--exclude=externals").Output()
	if err != nil {
		return nil, fmt.Errorf("chezmoi managed: %w", err)
	}
	var files []string
	for _, ln := range strings.Split(string(out), "\n") {
		if ln != "" {
			files = append(files, ln)
		}
	}
	return files, nil
}

type entry struct {
	name, link string
	mode       fs.FileMode
	data       []byte
}

// read lê os arquivos que existem hoje.
func (b *Backups) read(names []string) ([]entry, error) {
	names = append(slices.Clone(names), configFile)
	sort.Strings(names)
	var out []entry
	for _, n := range slices.Compact(names) {
		if !filepath.IsLocal(n) {
			return nil, fmt.Errorf("caminho inválido: %q", n)
		}
		p := filepath.Join(b.Home, n)
		fi, err := os.Lstat(p)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		e := entry{name: n, mode: fi.Mode().Perm()}
		switch {
		case fi.Mode()&fs.ModeSymlink != 0:
			e.link, err = os.Readlink(p)
		case fi.Mode().IsRegular():
			e.data, err = os.ReadFile(p)
		default:
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}

// List devolve os backups, do mais novo para o mais antigo.
func (b *Backups) List() ([]Backup, error) {
	des, err := os.ReadDir(b.Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Backup
	for _, de := range des {
		id, ok := strings.CutSuffix(de.Name(), suffix)
		p := strings.Split(id, "_") // data_quantidade_resumo
		if !ok || len(p) != 3 {
			continue
		}
		when, err := time.ParseInLocation(stamp, p[0], time.Local)
		n, nerr := strconv.Atoi(p[1])
		if err != nil || nerr != nil {
			continue
		}
		out = append(out, Backup{ID: id, When: when, Files: n, sum: p[2]})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out, nil
}

// Remove apaga uma cópia guardada (só uma que esteja na lista).
func (b *Backups) Remove(id string) error {
	list, err := b.List()
	if err != nil {
		return err
	}
	for _, bk := range list {
		if bk.ID == id {
			return os.Remove(filepath.Join(b.Dir, id+suffix))
		}
	}
	return fmt.Errorf("backup não encontrado: %q", id)
}

// Create guarda uma cópia. Se nada mudou desde a última, não cria outra (created=false).
func (b *Backups) Create() (created bool, err error) {
	created, err = b.create()
	if err == nil && created {
		b.prune()
	}
	return created, err
}

func (b *Backups) create() (bool, error) {
	names, err := b.Files()
	if err != nil {
		return false, err
	}
	own, err := userFiles(b.Home)
	if err != nil {
		return false, err
	}
	entries, err := b.read(append(slices.Clone(names), own...))
	if err != nil {
		return false, err
	}
	if len(entries) == 0 {
		return false, errors.New("nenhum arquivo para copiar")
	}
	sum := checksum(entries)
	old, err := b.List()
	if err != nil {
		return false, err
	}
	if len(old) > 0 && old[0].sum == sum {
		return false, nil
	}
	return true, b.store(entries, sum)
}

// store grava a cópia na pasta de backups.
func (b *Backups) store(entries []entry, sum string) error {
	// 0700/0600: os dotfiles podem ter dados pessoais
	if err := os.MkdirAll(b.Dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(b.Dir, "tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := write(tmp, entries); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	name := fmt.Sprintf("%s_%d_%s%s", b.Now().Format(stamp), len(entries), sum, suffix)
	return os.Rename(tmp.Name(), filepath.Join(b.Dir, name))
}

func write(w io.Writer, entries []entry) error {
	gz := gzip.NewWriter(w)
	tw := tar.NewWriter(gz)
	for _, e := range entries {
		h := &tar.Header{Name: e.name, Mode: int64(e.mode), Size: int64(len(e.data)), Typeflag: tar.TypeReg}
		if e.link != "" {
			h.Typeflag, h.Linkname = tar.TypeSymlink, e.link
		}
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		if _, err := tw.Write(e.data); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return gz.Close()
}

func (b *Backups) prune() {
	list, err := b.List()
	if err != nil {
		return
	}
	for i := Keep; i < len(list); i++ {
		os.Remove(filepath.Join(b.Dir, list[i].ID+suffix))
	}
}

// load lê um backup inteiro antes de escrever qualquer coisa.
func (b *Backups) load(id string) ([]entry, error) {
	f, err := os.Open(filepath.Join(b.Dir, filepath.Base(id)+suffix))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return decode(f)
}

// decode lê o conteúdo de uma cópia e recusa caminhos fora da HOME.
func decode(r io.Reader) ([]entry, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return nil, err
	}
	tr := tar.NewReader(gz)
	var out []entry
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		if !filepath.IsLocal(h.Name) {
			return nil, fmt.Errorf("caminho inválido no backup: %q", h.Name)
		}
		e := entry{name: h.Name, mode: fs.FileMode(h.Mode).Perm(), link: h.Linkname}
		if h.Typeflag == tar.TypeReg {
			if e.data, err = io.ReadAll(tr); err != nil {
				return nil, err
			}
		}
		out = append(out, e)
	}
}

// BackupFile é um arquivo dentro de uma cópia.
type BackupFile struct {
	Name  string
	Size  int
	Lines int // -1: não é texto (ou é um atalho)
	State FileState
}

// FileState compara o arquivo guardado com o que está no aparelho agora.
type FileState int

const (
	Same FileState = iota
	Changed
	Missing
)

func (b *Backups) state(e entry) FileState {
	p := filepath.Join(b.Home, e.name)
	fi, err := os.Lstat(p)
	if errors.Is(err, fs.ErrNotExist) {
		return Missing
	}
	if err != nil {
		return Changed
	}
	if e.link != "" {
		if link, err := os.Readlink(p); err != nil || link != e.link {
			return Changed
		}
		return Same
	}
	if !fi.Mode().IsRegular() || fi.Mode().Perm() != e.mode {
		return Changed
	}
	if data, err := os.ReadFile(p); err != nil || !bytes.Equal(data, e.data) {
		return Changed
	}
	return Same
}

// Contents diz o que há numa cópia (só lê).
func (b *Backups) Contents(id string) ([]BackupFile, error) {
	entries, err := b.load(id)
	if err != nil {
		return nil, err
	}
	out := make([]BackupFile, len(entries))
	for i, e := range entries {
		out[i] = BackupFile{Name: e.name, Size: len(e.data), Lines: countLines(e), State: b.state(e)}
	}
	return out, nil
}

func countLines(e entry) int {
	if e.link != "" || bytes.IndexByte(e.data, 0) >= 0 {
		return -1
	}
	n := bytes.Count(e.data, []byte("\n"))
	if len(e.data) > 0 && e.data[len(e.data)-1] != '\n' {
		n++ // última linha sem quebra
	}
	return n
}

// Restore volta os arquivos do backup. Antes guarda o estado atual, para dar para desfazer.
// Arquivos criados depois do backup não são apagados.
func (b *Backups) Restore(id string) error {
	entries, err := b.load(id)
	if err != nil {
		return err
	}
	// sem prune aqui: o backup escolhido não pode sumir no meio
	if _, err := b.create(); err != nil {
		return err
	}
	for _, e := range entries {
		if err := restore(filepath.Join(b.Home, e.name), e); err != nil {
			return err
		}
	}
	b.prune()
	return nil
}

func restore(path string, e entry) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".straw-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	_, err = tmp.Write(e.data)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if e.link != "" {
		if err := os.Remove(name); err != nil {
			return err
		}
		if err := os.Symlink(e.link, name); err != nil {
			return err
		}
	} else if err := os.Chmod(name, e.mode); err != nil {
		return err
	}
	return os.Rename(name, path) // troca de uma vez: não deixa arquivo pela metade
}
