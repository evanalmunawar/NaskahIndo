package compiler

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAngkaMeluap(t *testing.T) {
	const maks = "    x = 9223372036854775807\n"
	for _, isi := range []string{
		"x + 1",
		"x * 3",
		"-x - 2",
		"-(-x - 1)",
	} {
		dir := t.TempDir()
		nsk := filepath.Join(dir, "a.nsk")
		os.WriteFile(nsk, []byte("fungsi utama():\n"+maks+"    tampilkan "+isi+"\n"), 0o644)
		bin := filepath.Join(dir, "a")
		if err := BangunBerkas(nsk, bin); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(bin).CombinedOutput()
		if err == nil || !strings.Contains(string(out), "baris 3: hasil hitungan angka terlalu besar") {
			t.Errorf("%s: %q", isi, out)
		}
	}
}
