package compiler

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestKonstantaDanUlangiHuruf(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "atur.nsk"), []byte("SALAM = \"Halo\"\nDASAR = -5\n"), 0o644)
	utama := filepath.Join(dir, "utama.nsk")
	os.WriteFile(utama, []byte(`pakai atur

BATAS = 3
PI = 3,14
AKTIF = benar

fungsi utama():
    tampilkan SALAM + " " + SALAM[0]
    tampilkan DASAR + BATAS
    tampilkan PI * 2
    jika AKTIF:
        ulangi i dari 1 sampai BATAS:
            tampilkan i
    s = "a€é"
    ulangi c dalam s:
        s = s + c
        jika c == "€":
            lewati
        tampilkan c
    tampilkan s
    ulangi c dalam "":
        tampilkan "salah"
    ulangi c dalam SALAM + "!":
        jika c == "l":
            berhenti
        tampilkan c
`), 0o644)
	program := filepath.Join(dir, "program.exe")
	if err := BangunBerkas(utama, program); err != nil {
		t.Fatal(err)
	}
	mau := "Halo H\n-2\n6,28\n1\n2\n3\na\né\na€éa€é\nH\na\n"
	if out, err := exec.Command(program).CombinedOutput(); err != nil || string(out) != mau {
		t.Errorf("dapat %q, %v", out, err)
	}

	for _, sumber := range []string{
		"A = 1\nfungsi utama():\n    A = 2\n",
		"A = 1\nfungsi utama():\n    A += 2\n",
		"A = 1\nfungsi utama():\n    ulangi A dari 1 sampai 2:\n        tampilkan 1\n",
		"A = 1\nfungsi f(A: angka):\n    tampilkan A\nfungsi utama():\n    f(2)\n",
		"A = 1\nA = 2\nfungsi utama():\n    tampilkan A\n",
		"A = 1 + 2\nfungsi utama():\n    tampilkan A\n",
		"A = [1]\nfungsi utama():\n    tampilkan 1\n",
		"utama = 1\nfungsi utama():\n    tampilkan 1\n",
	} {
		if _, err := KeC(sumber); err == nil {
			t.Errorf("harusnya ditolak: %s", sumber)
		}
	}
}
