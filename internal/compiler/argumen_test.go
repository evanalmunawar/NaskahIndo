package compiler

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestArgumen(t *testing.T) {
	program := filepath.Join(t.TempDir(), "argumen.exe")
	err := Bangun(`fungsi utama():
    a = argumen()
    tampilkan panjang(a)
    ulangi x dalam a:
        tampilkan x
    jika panjang(a) > 0:
        a[0] = "ganti"
        hapus(a, 0)
    bebaskan(a)
`, program)
	if err != nil {
		t.Fatal(err)
	}
	for mau, arg := range map[string][]string{
		"0\n":                   nil,
		"3\nsatu\ndua kata\n\n": {"satu", "dua kata", ""},
	} {
		if out, err := exec.Command(program, arg...).CombinedOutput(); err != nil || string(out) != mau {
			t.Errorf("%q: dapat %q, %v", arg, out, err)
		}
	}
}
