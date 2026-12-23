package proc

import (
	"os"
	"strconv"
	"strings"
)

// MemoryMB é a RAM que este processo está usando agora, em MB. Devolve 0 onde o
// sistema não informa.
func MemoryMB() int {
	data, err := os.ReadFile("/proc/self/statm")
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(data))
	if len(fields) < 2 {
		return 0
	}
	pages, err := strconv.Atoi(fields[1])
	if err != nil {
		return 0
	}
	return (pages*os.Getpagesize() + 1<<19) >> 20
}
