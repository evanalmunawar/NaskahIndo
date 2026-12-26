package compiler

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestBisaAngka(t *testing.T) {
	program := filepath.Join(t.TempDir(), "bisa.exe")
	err := Bangun(`fungsi utama():
    ulangi s dalam ["12", " 1.000 ", "-3", "2,5", "abc", "", "1.00", "99999999999999999999"]:
        tampilkan teks(bisa_angka(s)) + " " + teks(bisa_desimal(s))
`, program)
	if err != nil {
		t.Fatal(err)
	}
	mau := "benar benar\nbenar benar\nbenar benar\nsalah benar\nsalah salah\nsalah salah\nsalah salah\nsalah benar\n"
	if keluaran, err := exec.Command(program).CombinedOutput(); err != nil || string(keluaran) != mau {
		t.Fatalf("dapat %q, %v", keluaran, err)
	}
}
