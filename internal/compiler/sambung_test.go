package compiler

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Menyambung di tempat tidak boleh mengubah teks yang juga dipegang tempat lain.
func TestSambungTeks(t *testing.T) {
	program := filepath.Join(t.TempDir(), "sambung.exe")
	err := Bangun(`struktur W:
    isi: teks

fungsi tambahi(p: teks) -> teks:
    p += "!"
    p += "?"
    hasil p

fungsi utama():
    s = "a"
    s += "b"
    t = s
    s += "c"
    d = [s]
    s += "d"
    w = W(s)
    s += "e"
    h = kamus(teks, teks)
    h[s] = s
    s += "f"
    tampilkan t + " " + d[0] + " " + w.isi + " " + h["abcde"] + " " + s
    u = tambahi(s)
    tampilkan s + " " + u
    s += s
    tampilkan s
    s = s + "-" + s
    tampilkan s
    x = "p"
    x += "q"
    x = x + teks(1) + "r" + teks(2)
    x += x + teks(3)
    tampilkan x
    ulangi c dalam x:
        x += c
    tampilkan x
    panjang_x = ""
    ulangi i dari 1 sampai 5000:
        panjang_x += "ab"
        jika i % 1000 == 0:
            d[0] = panjang_x
    tampilkan panjang(panjang_x) + panjang(d[0])
`, program)
	if err != nil {
		t.Fatal(err)
	}
	dua := "abcdefabcdef"
	x := "pq1r2pq1r23"
	mau := strings.Join([]string{"ab abc abcd abcde abcdef", "abcdef abcdef!?", dua, dua + "-" + dua, x, x + x, "20.000"}, "\n") + "\n"
	if out, err := exec.Command(program).CombinedOutput(); err != nil || string(out) != mau {
		t.Errorf("dapat %q, %v", out, err)
	}
}
