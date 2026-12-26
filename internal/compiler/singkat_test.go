package compiler

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestSingkatanDanLangkah(t *testing.T) {
	program := filepath.Join(t.TempDir(), "singkat.exe")
	err := Bangun(`struktur P:
    nama: teks
    skor: angka

fungsi utama():
    x = 10
    x += 5
    x -= 1
    x *= 2 + 1
    x %= 10
    tampilkan x
    y = 9,0
    y /= 2
    tampilkan y
    p = P("a", 1)
    p.nama += "b"
    p.skor += 4
    tampilkan p.nama + teks(p.skor)
    d = [1, 2]
    d[1] += 40
    tampilkan d
    h = kamus(teks, angka)
    h["a"] = 1
    h["a"] *= 7
    tampilkan h["a"]
    s = ""
    ulangi i dari 5 sampai 1 langkah -2:
        s += teks(i)
    ulangi i dari 0 sampai 10 langkah 4:
        jika i == 4:
            lewati
        s += " " + teks(i)
    ulangi i dari 1 sampai 5 langkah -1:
        s += "salah"
    ulangi i dari 9223372036854775806 sampai 9223372036854775807 langkah 5:
        s += " ujung"
    tampilkan s
    langkah = 0
    ulangi i dari 1 sampai 2 langkah langkah:
        tampilkan i
`, program)
	if err != nil {
		t.Fatal(err)
	}
	// Pesan error (stderr) keluar lebih dulu karena stdout ditampung saat dialirkan.
	mau := "baris 39: 'langkah' tidak boleh 0\n2\n4,5\nab5\n[1, 42]\n7\n531 0 8 ujung\n"
	out, _ := exec.Command(program).CombinedOutput()
	if string(out) != mau {
		t.Errorf("dapat %q, mau %q", out, mau)
	}

	for _, isi := range []string{
		"    x += 1\n",
		"    x = 1\n    x /= 2\n",
		"    d = [1]\n    d[acak(0, 0)] += 1\n",
		"    ulangi i dari 1 sampai 2 langkah 0,5:\n        tampilkan i\n",
	} {
		if _, err := KeC("fungsi utama():\n" + isi); err == nil {
			t.Errorf("harusnya ditolak: %s", isi)
		}
	}
}
