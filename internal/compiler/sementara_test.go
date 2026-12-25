package compiler

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// Teks yang keluar dari blok 'sementara' harus tetap utuh.
func TestSementara(t *testing.T) {
	sumber := `struktur Kartu:
    nama: teks

fungsi label(i: angka) -> teks:
    sementara:
        a = "no " + teks(i)
        sementara:
            hasil a + "!"

fungsi isi(d: daftar teks, k: Kartu):
    tambahkan(d, "t" + teks(1))
    k.nama = "k" + teks(2)

fungsi utama():
    s = "awal"
    d = daftar(teks)
    k = Kartu("x")
    sementara:
        s = "luar " + teks(7)
        isi(d, k)
        e = ["e" + teks(3)]
        d[0] = d[0] + e[0]
        j = Kartu("j" + teks(4))
        k = j
    ulangi i dari 1 sampai 100:
        sementara:
            x = label(i)
            y = "sampah " + x + teks(i)
            jika i == 100:
                s = s + "; " + x
    tampilkan s
    tampilkan d
    tampilkan k.nama
    tampilkan label(5)
`
	program := filepath.Join(t.TempDir(), "sementara.exe")
	if err := Bangun(sumber, program); err != nil {
		t.Fatal(err)
	}
	mau := "luar 7; no 100!\n[\"t1e3\"]\nj4\nno 5!\n"
	if keluaran, err := exec.Command(program).CombinedOutput(); err != nil || string(keluaran) != mau {
		t.Fatalf("dapat %q, %v", keluaran, err)
	}
}
