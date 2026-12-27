package compiler

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestBisaBaca(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "ada.txt"), []byte("isi"), 0o644)
	os.WriteFile(filepath.Join(dir, "nol.txt"), nil, 0o644)
	os.Mkdir(filepath.Join(dir, "folder"), 0o755)
	program := filepath.Join(dir, "program.exe")
	err := Bangun(`fungsi utama():
    ulangi f dalam ["ada.txt", "nol.txt", "folder", "tidak_ada.txt"]:
        tampilkan bisa_baca(f)
`, program)
	if err != nil {
		t.Fatal(err)
	}
	c := exec.Command(program)
	c.Dir = dir
	mau := "benar\nbenar\nsalah\nsalah\n"
	if out, err := c.CombinedOutput(); err != nil || string(out) != mau {
		t.Errorf("dapat %q, %v", out, err)
	}
}
