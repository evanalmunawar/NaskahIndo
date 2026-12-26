package compiler

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// Potongan teks dan daftarnya harus tetap utuh setelah dibawa keluar blok.
func TestSementaraDaftar(t *testing.T) {
	sumber := `struktur Wadah:
    isi: daftar teks

fungsi pecah(s: teks) -> daftar teks:
    sementara:
        hasil pisah(s + ";z", ";")

fungsi utama():
    luar = daftar(teks)
    w = Wadah(daftar(teks))
    h = kamus(teks, angka)
    w2 = Wadah(daftar(teks))
    sementara:
        a = pisah("a;b", ";")
        luar = a
        w.isi = pisah("c;d", ";")
        sementara:
            w2.isi = pisah("e;f", ";")
        h["k" + teks(1)] = 1
        h["k" + teks(1)] = 2
    ulangi i dari 1 sampai 200:
        sementara:
            sampah = "isi " + teks(i)
    tampilkan luar
    tampilkan w.isi
    tampilkan w2.isi
    tampilkan pecah("p;q")
    tampilkan kunci(h)
    tampilkan h["k1"]
`
	program := filepath.Join(t.TempDir(), "daftar.exe")
	if err := Bangun(sumber, program); err != nil {
		t.Fatal(err)
	}
	mau := "[\"a\", \"b\"]\n[\"c\", \"d\"]\n[\"e\", \"f\"]\n[\"p\", \"q\", \"z\"]\n[\"k1\"]\n2\n"
	if keluaran, err := exec.Command(program).CombinedOutput(); err != nil || string(keluaran) != mau {
		t.Fatalf("dapat %q, %v", keluaran, err)
	}
}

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
