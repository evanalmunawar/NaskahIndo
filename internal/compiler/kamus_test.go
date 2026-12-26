package compiler

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestKamus(t *testing.T) {
	jalankan := func(sumber string) (string, error) {
		program := filepath.Join(t.TempDir(), "kamus.exe")
		if err := Bangun(sumber, program); err != nil {
			return "", err
		}
		keluaran, err := exec.Command(program).CombinedOutput()
		return string(keluaran), err
	}
	keluaran, err := jalankan(`struktur Barang:
    stok: angka
    harga: kamus(angka, desimal)

fungsi isi(h: kamus(teks, angka)):
    sementara:
        h["be" + "ras"] = 75.000
        h[huruf_kecil("TELUR")] = 28.500

fungsi utama():
    h = kamus(teks, angka)
    tunda bebaskan(h)
    isi(h)
    h["gula"] = 1
    h["gula"] = h["gula"] + 1
    tampilkan h["beras"]
    tampilkan ada(h, "kopi")
    hapus(h, "beras")
    tampilkan panjang(h)
    tampilkan kunci(h)
    tampilkan h["gula"]

    n = kamus(angka, teks)
    ulangi i dari 1 sampai 1.000:
        sementara:
            n[i] = "no " + teks(i)
    ulangi i dari 1 sampai 500:
        hapus(n, i)
    tampilkan n[1.000] + " / " + n[501]
    tampilkan panjang(n)

    b = kamus(teks, Barang)
    b["a"] = Barang(3, kamus(angka, desimal))
    b["a"].stok = 4
    b["a"].harga[1] = 2
    tampilkan b["a"].stok
    tampilkan b["a"].harga[1]
    bebaskan(n)
`)
	mau := "75.000\nsalah\n2\n[\"telur\", \"gula\"]\n2\nno 1.000 / no 501\n500\n4\n2\n"
	if err != nil || keluaran != mau {
		t.Fatalf("dapat %q, %v", keluaran, err)
	}
	for _, isi := range []string{
		"h = kamus(logika, angka)",
		"h = kamus(teks, daftar angka)",
		"h = kamus(teks, angka)\n    h[1] = 2",
		"h = kamus(teks, angka)\n    h[\"a\"] = \"b\"",
		"h = kamus(teks, angka)\n    tampilkan h",
		"h = kamus(teks, angka)\n    tampilkan h[\"tidak\"]",
		"h = kamus(teks, angka)\n    hapus(h, \"tidak\")",
		"tampilkan ada([1], 1)",
	} {
		if _, err := jalankan("fungsi utama():\n    " + isi + "\n"); err == nil {
			t.Errorf("harusnya ditolak: %s", isi)
		}
	}
}
