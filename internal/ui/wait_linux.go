//go:build linux

package ui

import (
	"os"
	"os/signal"
	"syscall"
	"time"
	"unsafe"
)

// waiter dorme até chegar uma tecla ou a tela mudar de tamanho, sem acordar à toa.
type waiter struct {
	fd    int
	pipe  [2]int // o aviso de tamanho novo escreve aqui e acorda o select
	sizes chan os.Signal
}

func newWaiter(fd int) (*waiter, error) {
	w := &waiter{fd: fd, sizes: make(chan os.Signal, 1)}
	if err := syscall.Pipe2(w.pipe[:], syscall.O_NONBLOCK|syscall.O_CLOEXEC); err != nil {
		return nil, err
	}
	signal.Notify(w.sizes, syscall.SIGWINCH)
	go func() {
		for range w.sizes {
			syscall.Write(w.pipe[1], []byte{0})
		}
		syscall.Close(w.pipe[1])
		syscall.Close(w.pipe[0])
	}()
	return w, nil
}

func (w *waiter) close() {
	signal.Stop(w.sizes)
	close(w.sizes)
}

func setFd(set *syscall.FdSet, fd int) {
	n := int(unsafe.Sizeof(set.Bits[0])) * 8 // 32 ou 64 bits, conforme o aparelho
	set.Bits[fd/n] |= 1 << (fd % n)
}

func hasFd(set *syscall.FdSet, fd int) bool {
	n := int(unsafe.Sizeof(set.Bits[0])) * 8
	return set.Bits[fd/n]&(1<<(fd%n)) != 0
}

// wait devolve true se há tecla para ler. limit 0 espera sem prazo.
func (w *waiter) wait(limit time.Duration) (bool, error) {
	var set syscall.FdSet
	setFd(&set, w.fd)
	setFd(&set, w.pipe[0])
	var tv *syscall.Timeval
	if limit > 0 {
		t := syscall.NsecToTimeval(limit.Nanoseconds())
		tv = &t
	}
	if _, err := syscall.Select(max(w.fd, w.pipe[0])+1, &set, nil, nil, tv); err != nil {
		if err == syscall.EINTR {
			return false, nil
		}
		return false, err
	}
	if hasFd(&set, w.pipe[0]) {
		var b [16]byte
		syscall.Read(w.pipe[0], b[:])
	}
	return hasFd(&set, w.fd), nil
}
