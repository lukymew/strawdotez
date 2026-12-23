package app

import (
	"testing"
	"time"
)

func TestFusoNoAndroid(t *testing.T) {
	when := time.Date(2026, 12, 23, 20, 0, 0, 0, time.UTC)
	date := func() string { return "-0300\n" }
	if got := when.In(zone(true, date)).Hour(); got != 17 {
		t.Fatalf("20h UTC são 17h a -0300: %d", got)
	}
	if zone(false, date) != time.Local {
		t.Fatal("fora do Android vale o fuso do sistema")
	}
	if zone(true, func() string { return "" }) != time.Local {
		t.Fatal("sem resposta, fica como estava")
	}
}
