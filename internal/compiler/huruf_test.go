package compiler

import (
	"errors"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestHurufDanKeluar(t *testing.T) {
	program := filepath.Join(t.TempDir(), "huruf.exe")
	jalan := func(isi, mau string, kode int) {
		t.Helper()
		if err := Bangun(isi, program); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(program).CombinedOutput()
		var e *exec.ExitError
		dapat := 0
		if errors.As(err, &e) {
			dapat = e.ExitCode()
		}
		if string(out) != mau || dapat != kode {
			t.Errorf("dapat %q (kode %d), mau %q (kode %d)", out, dapat, mau, kode)
		}
	}
	jalan(`fungsi cek(x: angka) -> angka:
    jika x > 0:
        hasil x
    lainnya:
        keluar(3)

fungsi utama():
    s = "aé€z"
    tampilkan s[0] + s[1] + s[3]
    d = pisah(s, "")
    tampilkan panjang(d)
    tampilkan d[2]
    tampilkan panjang(pisah("", ""))
    simpan = ""
    ulangi i dari 0 sampai 2:
        simpan = simpan + s[i]
    tampilkan simpan
    tampilkan cek(0)
`, "aéz\n4\n€\n0\naé€\n", 3)
	jalan("fungsi utama():\n    s = \"ab\"\n    tampilkan s[2]\n", "baris 3: nomor 2 di luar teks (panjang 2)\n", 1)
	jalan("fungsi utama():\n    s = \"ab\"\n    tampilkan s[-1]\n", "baris 3: nomor -1 di luar teks (panjang 2)\n", 1)
	jalan("fungsi utama():\n    keluar(300)\n", "keluar: kode harus 0 sampai 255\n", 1)

	if _, err := KeC("fungsi utama():\n    s = \"ab\"\n    s[0] = \"c\"\n"); err == nil {
		t.Error("mengganti huruf harusnya ditolak")
	}
}
