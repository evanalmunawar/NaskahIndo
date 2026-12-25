package compiler

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestPustaka(t *testing.T) {
	bangun := func(sumber string) (string, error) {
		program := filepath.Join(t.TempDir(), "pustaka.exe")
		return program, Bangun(sumber, program)
	}
	program, err := bangun(`pustaka "math.h" tautkan "m":
    fungsi sqrt(x: desimal) -> desimal

pustaka "stdlib.h":
    fungsi abs(x: angka) -> angka
    fungsi getenv(nama: teks) -> teks

pustaka "unistd.h":
    fungsi sleep(detik: angka)

fungsi utama():
    sleep(0)
    tampilkan sqrt(16)
    tampilkan abs(-7) + 1
    tampilkan getenv("TIDAK_ADA_NASKAH") == ""
`)
	if err != nil {
		t.Fatal(err)
	}
	if keluaran, err := exec.Command(program).Output(); err != nil || string(keluaran) != "4\n8\nbenar\n" {
		t.Fatalf("dapat %q, %v", keluaran, err)
	}

	for _, sumber := range []string{
		"pustaka \"math.h>\":\n    fungsi sqrt(x: desimal) -> desimal\nfungsi utama():\n    tampilkan 1\n",
		"pustaka \"math.h\" tautkan \"m -x\":\n    fungsi sqrt(x: desimal) -> desimal\nfungsi utama():\n    tampilkan 1\n",
		"pustaka \"math.h\":\n    fungsi tidak_ada() -> angka\nfungsi utama():\n    tampilkan tidak_ada()\n",
		"pustaka \"stdlib.h\":\n    fungsi abs(x: angka) -> teks\nfungsi utama():\n    tampilkan abs(1)\n",
		"pustaka \"stdlib.h\":\n    fungsi abs(x: daftar angka)\nfungsi utama():\n    tampilkan 1\n",
	} {
		if _, err := bangun(sumber); err == nil {
			t.Errorf("harusnya ditolak: %s", sumber)
		}
	}
}
