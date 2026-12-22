//go:build linux

package ui

import (
	"syscall"
	"testing"
	"time"
)

func TestEsperaTeclaETamanho(t *testing.T) {
	var p [2]int
	if err := syscall.Pipe(p[:]); err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(p[0])
	defer syscall.Close(p[1])
	w, err := newWaiter(p[0])
	if err != nil {
		t.Fatal(err)
	}
	defer w.close()

	if ok, err := w.wait(10 * time.Millisecond); ok || err != nil {
		t.Fatal("sem tecla, só o prazo:", ok, err)
	}
	syscall.Kill(syscall.Getpid(), syscall.SIGWINCH)
	start := time.Now()
	if ok, err := w.wait(5 * time.Second); ok || err != nil || time.Since(start) > 4*time.Second {
		t.Fatal("tamanho novo deveria acordar:", ok, err, time.Since(start))
	}
	syscall.Write(p[1], []byte("x"))
	if ok, err := w.wait(0); !ok || err != nil {
		t.Fatal("tecla:", ok, err)
	}
}
