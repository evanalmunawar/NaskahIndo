package compiler

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestHapusDanOlahTeks(t *testing.T) {
	jalankan := func(isi string) (string, error) {
		program := filepath.Join(t.TempDir(), "olah.exe")
		if err := Bangun("fungsi utama():\n"+isi, program); err != nil {
			return "", err
		}
		keluaran, err := exec.Command(program).CombinedOutput()
		return string(keluaran), err
	}
	keluaran, err := jalankan(`    d = ["a", "b", "c", "d"]
    hapus(d, 0)
    hapus(d, 2)
    hapus(d, 0)
    tampilkan d
    s = "Kopi é Susu"
    tampilkan potong(s, 0, 3)
    tampilkan potong(s, 5, 5)
    tampilkan potong(s, 0, -1) == ""
    tampilkan posisi(s, "Susu")
    tampilkan posisi(s, "teh")
    tampilkan ganti("a-b-c", "-", " + ")
    tampilkan ganti("aaa", "a", "")  == ""
    tampilkan huruf_besar(s)
    tampilkan huruf_kecil(s)
    sementara:
        s = huruf_besar(potong(s, 0, 3))
    tampilkan s
`)
	mau := "[\"c\"]\nKopi\né\nbenar\n7\n-1\na + b + c\nbenar\nKOPI é SUSU\nkopi é susu\nKOPI\n"
	if err != nil || keluaran != mau {
		t.Fatalf("dapat %q, %v", keluaran, err)
	}
	for _, isi := range []string{"    d = [1]\n    hapus(d, 1)\n", "    tampilkan potong(\"ab\", 0, 2)\n"} {
		if _, err := jalankan(isi); err == nil {
			t.Errorf("harusnya gagal: %s", isi)
		}
	}
}
