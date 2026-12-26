package compiler

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// Teks yang masih dipakai tidak boleh ikut terbebas saat tempat asalnya diubah.
func TestTeksOtomatis(t *testing.T) {
	sumber := `struktur Kartu:
    nama: teks

fungsi buat(i: angka) -> teks:
    hasil "n" + teks(i)

fungsi ubah(d: daftar teks, h: kamus(teks, teks), k: Kartu) -> teks:
    d[0] = buat(100)
    h["a"] = buat(200)
    k.nama = buat(300)
    hapus(d, 1)
    hasil "|"

fungsi ganti_param(s: teks) -> teks:
    lama = s
    s = s + "?"
    hasil lama + s

fungsi pertama() -> teks:
    d = pisah("x;y", ";")
    s = d[0]
    bebaskan(d)
    hasil s

fungsi utama():
    d = [buat(1), buat(2)]
    h = kamus(teks, teks)
    h["a"] = buat(3)
    k = Kartu(buat(4))
    a = d[0]
    b = h["a"]
    c = k.nama
    tampilkan d[0] + d[1] + h["a"] + k.nama + ubah(d, h, k)
    tampilkan a + b + c
    tampilkan d[0] + h["a"] + k.nama
    a = a
    tampilkan ganti_param(a)
    tampilkan ganti_param(d[0]) + d[0]
    tampilkan pertama()
    x = buat(5)
    y = x
    x = "z"
    tampilkan x + y
    ulangi i dari 1 sampai 50:
        t = buat(i)
        jika i % 2 == 0:
            lewati
        selama panjang(t) < 4:
            t = t + "."
        jika i == 49:
            tampilkan t
            berhenti
    d[0] = d[0]
    h["a"] = h["a"]
    daftar_kunci = kunci(h)
    hapus(h, daftar_kunci[0])
    tampilkan daftar_kunci[0] + d[0]
    tunda bebaskan(k)
    tunda bebaskan(h)
    bebaskan(d)
    bebaskan(daftar_kunci)
`
	program := filepath.Join(t.TempDir(), "otomatis.exe")
	if err := Bangun(sumber, program); err != nil {
		t.Fatal(err)
	}
	mau := "n1n2n3n4|\nn1n3n4\nn100n200n300\nn1n1?\nn100n100?n100\nx\nzn5\nn49.\nan100\n"
	if keluaran, err := exec.Command(program).CombinedOutput(); err != nil || string(keluaran) != mau {
		t.Fatalf("dapat %q, %v", keluaran, err)
	}
}
