package compiler

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestUlangiDalam(t *testing.T) {
	program := filepath.Join(t.TempDir(), "dalam.exe")
	err := Bangun(`struktur Barang:
    nama: teks

fungsi cari(d: daftar teks) -> teks:
    ulangi x dalam d:
        jika x == "b":
            hasil x + "!"
    hasil ""

fungsi utama():
    dalam = ["a", "b", "c"]
    ulangi x dalam dalam:
        jika x == "b":
            lewati
        tampilkan x
    ulangi x dalam pisah("1,2,3", ","):
        jika x == "3":
            berhenti
        tampilkan x
    h = kamus(teks, angka)
    h["beras"] = 1
    h["gula"] = 2
    ulangi k dalam h:
        tampilkan k + "=" + teks(h[k])
    ulangi b dalam [Barang("teh")]:
        tampilkan b.nama
    tampilkan cari(dalam)
    ulangi x dalam daftar(angka):
        tampilkan x
    ulangi x dalam dalam:
        jika panjang(dalam) < 5:
            tambahkan(dalam, x + x)
    tampilkan dalam
`, program)
	if err != nil {
		t.Fatal(err)
	}
	mau := "a\nc\n1\n2\nberas=1\ngula=2\nteh\nb!\n[\"a\", \"b\", \"c\", \"aa\", \"bb\"]\n"
	if keluaran, err := exec.Command(program).CombinedOutput(); err != nil || string(keluaran) != mau {
		t.Fatalf("dapat %q, %v", keluaran, err)
	}
	if _, err := KeC("fungsi utama():\n    ulangi x dalam 5:\n        tampilkan x\n"); err == nil {
		t.Error("harusnya ditolak")
	}
}
