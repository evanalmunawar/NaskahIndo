package compiler

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestPenunjuk(t *testing.T) {
	const pustaka = `pustaka "stdio.h":
    fungsi tmpfile() -> penunjuk
    fungsi fclose(f: penunjuk) -> angka
pustaka "stdlib.h":
    fungsi getenv(nama: teks) -> penunjuk
    fungsi abs(x: angka) -> angka
`
	program := filepath.Join(t.TempDir(), "penunjuk.exe")
	err := Bangun(pustaka+`struktur Wadah:
    isi: penunjuk

fungsi buka() -> penunjuk:
    hasil tmpfile()

fungsi utama():
    w = Wadah(buka())
    d = [w.isi]
    tampilkan w.isi != kosong
    tampilkan d[0] == w.isi
    tampilkan getenv("TIDAK_ADA_NASKAH") == kosong
    tampilkan fclose(w.isi)
`, program)
	if err != nil {
		t.Fatal(err)
	}
	mau := "benar\nbenar\nbenar\n0\n"
	if out, err := exec.Command(program).CombinedOutput(); err != nil || string(out) != mau {
		t.Fatalf("dapat %q, %v", out, err)
	}

	for _, isi := range []string{
		"    p = tmpfile()\n    tampilkan p\n",
		"    p = tmpfile()\n    tampilkan teks(p)\n",
		"    p = tmpfile()\n    bebaskan(p)\n",
		"    p = tmpfile()\n    p = 1\n",
		"    tampilkan fclose(\"a\")\n",
		"    tampilkan tmpfile() + 1\n",
	} {
		if _, err := KeC(pustaka + "fungsi utama():\n" + isi); err == nil {
			t.Errorf("harusnya ditolak: %s", isi)
		}
	}

	// Fungsi C yang tidak mengembalikan pointer tidak boleh dianggap penunjuk.
	salah := "pustaka \"stdlib.h\":\n    fungsi abs(x: angka) -> penunjuk\nfungsi utama():\n    p = abs(1)\n"
	if err := Bangun(salah, program); err == nil {
		t.Error("abs sebagai penunjuk harusnya ditolak")
	}
}
