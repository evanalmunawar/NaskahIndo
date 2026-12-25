package compiler

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestPisah(t *testing.T) {
	program := filepath.Join(t.TempDir(), "pisah.exe")
	err := Bangun(`fungsi utama():
    tampilkan pisah("beras;75000", ";")
    tampilkan pisah("a::::b", "::")
    tampilkan pisah("", ",")
    tampilkan angka(pisah("x=12.000", "=")[1]) + 1
`, program)
	if err != nil {
		t.Fatal(err)
	}
	mau := "[\"beras\", \"75000\"]\n[\"a\", \"\", \"b\"]\n[\"\"]\n12.001\n"
	if keluaran, err := exec.Command(program).CombinedOutput(); err != nil || string(keluaran) != mau {
		t.Fatalf("dapat %q, %v", keluaran, err)
	}
}
