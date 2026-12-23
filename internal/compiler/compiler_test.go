package compiler

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestJalankan(t *testing.T) {
	sumber := "fungsi utama():\n    tampilkan 2 + 3 * 4\n    tampilkan (2 + 3) * 4\n    tampilkan 7 / 2\n    tampilkan 7 / 2.0\n    tampilkan \"a\\b 100%?\"\n"
	program := filepath.Join(t.TempDir(), "uji.exe")
	if err := Bangun(sumber, program); err != nil {
		t.Fatal(err)
	}
	keluaran, err := exec.Command(program).Output()
	if err != nil {
		t.Fatal(err)
	}
	mau := "14\n20\n3\n3.5\na\\b 100%?\n"
	if string(keluaran) != mau {
		t.Fatalf("dapat %q", keluaran)
	}
}

func TestDitolak(t *testing.T) {
	for _, isi := range []string{`"a" + 1`, "5.0 % 2", "(1 + 2", "1 2", "x"} {
		if _, err := KeC("fungsi utama():\n    tampilkan " + isi + "\n"); err == nil {
			t.Errorf("harusnya ditolak: %s", isi)
		}
	}
}
