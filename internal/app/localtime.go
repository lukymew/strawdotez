package app

import (
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/lukymew/strawdotez/internal/proc"
)

// LocalTime é o horário para mostrar na tela. No Android o Go não descobre o fuso e
// usa UTC; aqui ele é perguntado ao "date", uma vez. Os nomes dos backups não mudam.
func LocalTime(t time.Time) time.Time {
	return t.In(localZone())
}

var localZone = sync.OnceValue(func() *time.Location {
	// o binário das releases é "linux" mesmo no Termux
	android := runtime.GOOS == "android" || strings.Contains(os.Getenv("PREFIX"), "com.termux")
	return zone(android, func() string {
		out, _ := proc.Command("date", "+%z").Output()
		return string(out)
	})
})

// zone escolhe o fuso: fora do Android vale o do Go; nele, a diferença que o date
// informa (como "-0300").
func zone(android bool, date func() string) *time.Location {
	if !android {
		return time.Local
	}
	t, err := time.Parse("-0700", strings.TrimSpace(date()))
	if err != nil {
		return time.Local
	}
	_, offset := t.Zone()
	return time.FixedZone("", offset)
}
