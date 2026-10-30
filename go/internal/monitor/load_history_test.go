package monitor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadHistoryGates(t *testing.T) {
	dir := t.TempDir()
	old := tempBaseDir
	tempBaseDir = dir
	t.Cleanup(func() { tempBaseDir = old })

	// (а) load.* НЕ ловит cpu.*/wifi.* — через СУЩЕСТВУЮЩИЕ функции
	saveTempPoint("load", "55")
	matches, _ := filepath.Glob(filepath.Join(dir, "load.*"))
	if len(matches) != 1 {
		t.Fatalf("load.* должен найти 1 файл, найдено %d", len(matches))
	}
	cpuMatches, _ := filepath.Glob(filepath.Join(dir, "cpu.*"))
	wifiMatches, _ := filepath.Glob(filepath.Join(dir, "wifi.*"))
	if len(cpuMatches) != 0 || len(wifiMatches) != 0 {
		t.Fatalf("load.* не должен создавать cpu/wifi")
	}

	// (б) saveTempPoint пишет / readTempHistory читает — через родовые
	hist := readTempHistory("load.*")
	found := false
	for _, line := range hist {
		if strings.Contains(line, "|55") {
			found = true
		}
	}
	if !found {
		t.Fatalf("записанная точка load не читается: %q", hist)
	}

	// cleanup маркер через существующий cleanupOldTemp
	cleanupOldTemp("load", ".load_cleanup")
	if _, err := os.Stat(filepath.Join(dir, ".load_cleanup")); err != nil {
		t.Fatalf(".load_cleanup не создан: %v", err)
	}
}
