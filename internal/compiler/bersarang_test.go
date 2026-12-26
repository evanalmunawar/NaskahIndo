package compiler

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestDaftarBersarang(t *testing.T) {
	program := filepath.Join(t.TempDir(), "bersarang.exe")
	err := Bangun(`struktur Papan:
    isi: daftar daftar teks

fungsi buat() -> daftar daftar angka:
    hasil [[1, 2], [3]]

fungsi utama():
    d = buat()
    tampilkan d
    d[0][1] += 10
    tambahkan(d[1], 4)
    hapus(d[0], 0)
    tampilkan d
    tampilkan panjang(d[1])
    p = Papan([["a"]])
    p.isi[0][0] += "b" + teks(1)
    tambahkan(p.isi, ["c"])
    tampilkan p.isi
    k = daftar(daftar daftar logika)
    tambahkan(k, [[benar]])
    tampilkan k
    ulangi b dalam buat():
        ulangi x dalam b:
            tampilkan x
    ulangi b dalam d:
        bebaskan(b)
    bebaskan(d)
`, program)
	if err != nil {
		t.Fatal(err)
	}
	mau := "[[1, 2], [3]]\n[[12], [3, 4]]\n2\n[[\"ab1\"], [\"c\"]]\n[[[benar]]]\n1\n2\n3\n"
	if out, err := exec.Command(program).CombinedOutput(); err != nil || string(out) != mau {
		t.Errorf("dapat %q, %v", out, err)
	}

	for _, isi := range []string{
		"    d = [[1], [\"a\"]]\n",
		"    d = [[1]]\n    d[0] = 1\n",
		"    d = [[1]]\n    tambahkan(d, 2)\n",
		"    d = [[1]]\n    tampilkan teks(d)\n",
		"    d = [kamus(teks, angka)]\n",
	} {
		if _, err := KeC("fungsi utama():\n" + isi); err == nil {
			t.Errorf("harusnya ditolak: %s", isi)
		}
	}
}
