package app

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// DiffRow é uma diferença: a linha como está na cópia e como está agora. O número 0
// quer dizer que aquele lado não tem a linha.
type DiffRow struct {
	OldN, NewN int
	Old, New   string
}

// maxDiffCells limita a memória da comparação (linhas da cópia × linhas de agora).
const maxDiffCells = 4_000_000

// Diff compara um arquivo da cópia com o de agora, só lendo. Sem linhas diferentes
// (atalho, binário ou só a permissão mudou) a lista vem vazia.
func (b *Backups) Diff(id, name string) ([]DiffRow, error) {
	entries, err := b.load(id)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if e.name != name {
			continue
		}
		p := filepath.Join(b.Home, e.name)
		fi, err := os.Lstat(p)
		if err != nil {
			return nil, err
		}
		if countLines(e) < 0 || !fi.Mode().IsRegular() {
			return nil, nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		if countLines(entry{data: data}) < 0 {
			return nil, nil
		}
		return diffLines(splitLines(e.data), splitLines(data)), nil
	}
	return nil, errors.Join(fs.ErrNotExist, errors.New(name))
}

// Lines devolve o texto guardado de um arquivo da cópia, só lendo. Atalho e binário
// vêm sem linhas.
func (b *Backups) Lines(id, name string) ([]string, error) {
	entries, err := b.load(id)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if e.name == name {
			if countLines(e) < 0 {
				return nil, nil
			}
			return splitLines(e.data), nil
		}
	}
	return nil, errors.Join(fs.ErrNotExist, errors.New(name))
}

func splitLines(data []byte) []string {
	if len(data) == 0 {
		return nil
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

// diffLines devolve só o que difere, pela maior sequência comum de linhas. Num trecho
// trocado, a linha que saiu e a que entrou vêm na mesma DiffRow.
func diffLines(old, cur []string) []DiffRow {
	start := 0
	for start < len(old) && start < len(cur) && old[start] == cur[start] {
		start++
	}
	n, m := len(old)-start, len(cur)-start
	for n > 0 && m > 0 && old[start+n-1] == cur[start+m-1] {
		n, m = n-1, m-1
	}
	a, b := old[start:start+n], cur[start:start+m]

	var common []int32 // common[i*(m+1)+j]: linhas em comum de a[i:] e b[j:]
	if (n+1)*(m+1) <= maxDiffCells {
		common = make([]int32, (n+1)*(m+1))
		for i := n - 1; i >= 0; i-- {
			for j := m - 1; j >= 0; j-- {
				k := i*(m+1) + j
				if a[i] == b[j] {
					common[k] = common[k+m+2] + 1
				} else {
					common[k] = max(common[k+m+1], common[k+1])
				}
			}
		}
	}

	var out []DiffRow
	var gone, came []int
	flush := func() {
		for k := range max(len(gone), len(came)) {
			var r DiffRow
			if k < len(gone) {
				r.OldN, r.Old = start+gone[k]+1, a[gone[k]]
			}
			if k < len(came) {
				r.NewN, r.New = start+came[k]+1, b[came[k]]
			}
			out = append(out, r)
		}
		gone, came = nil, nil
	}
	i, j := 0, 0
	for i < n || j < m {
		switch {
		case common != nil && i < n && j < m && a[i] == b[j]:
			flush()
			i, j = i+1, j+1
		case j >= m || (i < n && (common == nil || common[(i+1)*(m+1)+j] >= common[i*(m+1)+j+1])):
			gone = append(gone, i)
			i++
		default:
			came = append(came, j)
			j++
		}
	}
	flush()
	return out
}
