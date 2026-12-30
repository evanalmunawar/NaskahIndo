package compiler

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"naskahindo/internal/checker"
	"naskahindo/internal/lexer"
	"naskahindo/internal/parser"
)

func periksaGo(t *testing.T, folder, sumber string) string {
	token, err := lexer.Pindai(sumber)
	if err != nil {
		t.Fatal(err)
	}
	p, err := parser.Urai(token)
	if err != nil {
		t.Fatalf("%q: %v", sumber, err)
	}
	if len(p.Pakai) > 0 {
		if err := gabungModul(p, folder, "a.nsk", map[string]string{}); err != nil {
			return err.Error() + "\n"
		}
	}
	if err := checker.Periksa(p); err != nil {
		return err.Error() + "\n"
	}
	return pohonProgram(p)
}

// Pemeriksa tipe versi NaskahIndo harus memberi tipe dan pesan yang sama.
func TestCekNaskah(t *testing.T) {
	dir := t.TempDir()
	program := filepath.Join(dir, "cek.exe")
	if err := BangunBerkas("../../alat/cek.nsk", program); err != nil {
		t.Fatal(err)
	}
	berkas := filepath.Join(dir, "a.nsk")
	jalan := func(isi string) string {
		if err := os.WriteFile(berkas, []byte(isi), 0o644); err != nil {
			t.Fatal(err)
		}
		out, _ := exec.Command(program, berkas).CombinedOutput()
		return string(out)
	}
	di := func(isi ...string) string { return "fungsi utama():\n    " + strings.Join(isi, "\n    ") + "\n" }

	sah := []string{
		di("a = 1 + 2 * 3", "b = a / 2", "c = -b + a", `s = "x" + teks(c)`, "l = bukan (a > b) atau s == \"y\" dan benar", "tampilkan l"),
		di("d = [1, 2,5]", "d[0] += 1", "tambahkan(d, 3)", "hapus(d, 0)", "tampilkan panjang(d) + panjang(\"ab\")", "e = [d, daftar(desimal)]", "tampilkan e[0][1]"),
		di("x = 0", "selama x < 3:", "    x += 1", "    jika x == 2:", "        lewati", "    atau jika x > 2:", "        berhenti", "    lainnya:", "        y = x", "    y = \"boleh, y yang tadi sudah hilang\""),
		di("ulangi i dari 1 sampai 3 langkah 1:", "    tampilkan i", "ulangi c dalam \"abc\":", "    tampilkan c[0]", "ulangi i dalam [\"a\"]:", "    tampilkan i + \"b\"", "sementara:", "    tampilkan 1"),
		"fungsi f(a: desimal, b: daftar teks) -> desimal:\n    jika a > 0:\n        hasil 1\n    lainnya:\n        hasil a\nfungsi g(p: penunjuk) -> logika:\n    hasil p == kosong\nfungsi utama():\n    x = f(2, [\"a\"])\n    f(x, daftar(teks))\n    tampilkan g(kosong)\n",
		di(`s = potong("abc", 0, 1) + ganti(huruf_besar("a"), "A", huruf_kecil("B"))`, `d = pisah(s, "")`, "n = posisi(s, d[0]) + angka(s) + acak(1, 2)", "x = desimal(s)", `t = tanggal(1, 2, 2026)`, "tampilkan selisih_hari(sekarang(), t)", `tampilkan format(t, "HH") + rupiah(n) + uang(x, "IDR")`),
		di(`tulis_file("a", "b")`, "d = baca_baris(\"a\")", "ada = ada_file(\"a\") dan bisa_baca(\"a\")", "tunda bebaskan(d)", "bebaskan(d)", "keluar(0)"),
		"struktur S:\n    a: angka\n    lain: S\n    d: daftar T\nstruktur T:\n    x: desimal\nfungsi f(s: S) -> S:\n    hasil s.lain\nfungsi utama():\n    s = S(1, kosong, [T(2)])\n    s.a += 1\n    s.d[0].x = 3\n    s.lain = f(s)\n    tampilkan s.lain == kosong\n    S(2, s, daftar(T))\n    bebaskan(s)\n",
		"struktur S:\n    a: angka\nfungsi utama():\n    k = kamus(teks, S)\n    k[\"a\"] = S(1)\n    n = kamus(angka, desimal)\n    n[1] = 2\n    n[1] += 1\n    tampilkan k[\"a\"].a + panjang(n)\n    tampilkan ada(n, 1)\n    ulangi x dalam k:\n        tampilkan x + \"!\"\n    ulangi y dalam kunci(n):\n        tampilkan y + 1\n    hapus(n, 1)\n    bebaskan(k)\n",
		"pustaka \"math.h\" tautkan \"m\":\n    fungsi sqrt(x: desimal) -> desimal\npustaka \"stdio.h\":\n    fungsi fopen(n: teks, m: teks) -> penunjuk\n    fungsi fclose(f: penunjuk) -> angka\nfungsi utama():\n    tampilkan sqrt(4)\n    f = fopen(\"a\", \"r\")\n    jika f != kosong:\n        fclose(f)\n",
	}
	for _, sumber := range sah {
		mau := periksaGo(t, dir, sumber)
		if !strings.HasPrefix(mau, "(") {
			t.Fatalf("%q: checker Go menolak: %s", sumber, mau)
		}
		if dapat := jalan(sumber); dapat != mau {
			t.Errorf("sumber %.200q\ndapat: %.600q\nmau:   %.600q", sumber, dapat, mau)
		}
	}

	salah := []string{
		"fungsi a():\n    tampilkan 1\n",
		"fungsi utama(a: angka):\n    tampilkan a\n",
		"fungsi utama():\n    tampilkan 1\nfungsi utama():\n    tampilkan 1\n",
		"fungsi panjang():\n    tampilkan 1\n",
		"fungsi f(a: Apa):\n    tampilkan 1\nfungsi utama():\n    tampilkan 1\n",
		"fungsi f(a: angka, a: angka):\n    tampilkan 1\nfungsi utama():\n    tampilkan 1\n",
		"fungsi f() -> angka:\n    jika benar:\n        hasil 1\nfungsi utama():\n    tampilkan f()\n",
		"fungsi f():\n    tampilkan 1\nfungsi utama():\n    x = f()\n",
		"fungsi f(a: angka):\n    hasil a\nfungsi utama():\n    f(1)\n",
		"fungsi f(a: angka):\n    tampilkan a\nfungsi utama():\n    f(\"a\")\n",
		"fungsi f(a: angka):\n    tampilkan a\nfungsi utama():\n    f()\n",
	}
	for _, isi := range []string{
		"tampilkan x", "tampilkan g()", "tampilkan 1 + \"a\"", "tampilkan 1,5 % 2", "tampilkan bukan 1",
		"tampilkan -\"a\"", "tampilkan 99999999999999999999", "tampilkan []", "tampilkan [kosong]", "tampilkan [1, \"a\"]",
		"tampilkan 1[0]", "tampilkan kosong", "tampilkan teks([1])", "tampilkan panjang(1)", "tampilkan 1 < \"a\"",
		"tampilkan potong(1, 2, 3)", "tampilkan posisi(\"a\")", "x = keluar(1)", "bebaskan(1)", "bebaskan(x)", "tampilkan bebaskan(x)", "x = kosong", "x = daftar(Apa)", "berhenti", "tampilkan (1).a",
	} {
		salah = append(salah, di(isi))
	}
	for _, c := range [][]string{
		{"x = 1", "bebaskan(x)"}, {"x = 1", "x = \"a\""}, {"s = \"a\"", "s[0] = \"b\""}, {"d = [1]", "d[0] = \"a\""}, {"d = [1]", "tambahkan(d, \"a\")"},
		{"jika 1:", "    tampilkan 1"}, {"selama 1:", "    tampilkan 1"}, {"ulangi i dari 1 sampai 2,5:", "    tampilkan i"},
		{"i = 1", "ulangi i dari 1 sampai 2:", "    tampilkan i"}, {"ulangi i dalam 5:", "    tampilkan i"},
		{"jika benar:", "    y = 1", "tampilkan y"},
	} {
		salah = append(salah, di(c...))
	}
	const s = "struktur S:\n    a: angka\nfungsi utama():\n    "
	salah = append(salah,
		"struktur angka:\n    a: angka\n"+di("tampilkan 1"),
		"struktur panjang:\n    a: angka\n"+di("tampilkan 1"),
		"struktur S:\n    a: angka\n    a: teks\n"+di("tampilkan 1"),
		"struktur S:\n    a: Apa\n"+di("tampilkan 1"),
		"struktur S:\n    a: angka\nstruktur S:\n    a: angka\n"+di("tampilkan 1"),
		"struktur utama:\n    a: angka\n"+di("tampilkan 1"),
		s+"x = S()\n", s+"x = S(\"a\")\n", s+"tampilkan S(1)\n", s+"tampilkan S(1).b\n",
		s+"tampilkan S(1) == S(1)\n", s+"tampilkan teks(S(1))\n", s+"x = S(1)\n    x.a = \"b\"\n",
	)
	for _, isi := range []string{
		"x = kamus(logika, angka)", "x = kamus(teks, Apa)", "x = kamus(teks, angka)\n    x[1] = 2", "x = kamus(teks, angka)\n    tampilkan ada(x, 1)",
		"x = kamus(teks, angka)\n    tambahkan(x, 1)", "x = [kamus(teks, angka)]", "x = [1]\n    tampilkan kunci(x)", "x = kamus(teks, angka)\n    tampilkan x",
	} {
		salah = append(salah, di(isi))
	}
	for _, p := range []string{
		"pustaka \"a b.h\":\n    fungsi f()", "pustaka \"a.h\" tautkan \"-x\":\n    fungsi f()", "pustaka \"a.h\":\n    fungsi main()",
		"pustaka \"a.h\":\n    fungsi utama()", "pustaka \"a.h\":\n    fungsi panjang()", "pustaka \"a.h\":\n    fungsi f()\n    fungsi f()",
		"pustaka \"a.h\":\n    fungsi f() -> tanggal", "pustaka \"a.h\":\n    fungsi f(x: daftar angka)",
	} {
		salah = append(salah, p+"\n"+di("tampilkan 1"))
	}
	for _, sumber := range salah {
		mau := periksaGo(t, dir, sumber)
		if strings.HasPrefix(mau, "(") {
			t.Fatalf("%q: checker Go menerima", sumber)
		}
		if dapat := jalan(sumber); dapat != mau {
			t.Errorf("%q: dapat %q, mau %q", sumber, dapat, mau)
		}
	}

	// Modul dan konstanta, termasuk pesan salah yang menyebut nama modulnya.
	for _, modul := range []string{
		"BATAS = -3\nSALAM = \"hai\"\nfungsi sapa() -> teks:\n    hasil SALAM\n",
		"BATAS = 1 + 2\n",
		"BATAS = 1\nfungsi sapa() -> teks:\n    hasil BATAS\n",
		"BATAS = 1\nfungsi sapa() -> teks:\n    berhenti\n",
		"BATAS = 1\nfungsi sapa() -> teks:\n    BATAS = 2\n    hasil \"\"\n",
		"BATAS = 1\nfungsi utama():\n    tampilkan 1\n",
		"pustaka \"a b\":\n    fungsi f()\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, "lain.nsk"), []byte(modul), 0o644); err != nil {
			t.Fatal(err)
		}
		sumber := "pakai lain\n" + di("tampilkan sapa()", "tampilkan BATAS + 1")
		if mau, dapat := periksaGo(t, dir, sumber), jalan(sumber); dapat != mau {
			t.Errorf("modul %q: dapat %q, mau %q", modul, dapat, mau)
		}
	}
	for _, sumber := range []string{
		"A = 1\n" + di("A = 2"), "A = 1\n" + di("ulangi A dari 1 sampai 2:", "    tampilkan 1"),
		"A = 1\nA = 2\n" + di("tampilkan A"), "A = [1]\n" + di("tampilkan 1"), "panjang = 1\n" + di("tampilkan 1"),
		"A = 1\nfungsi f(A: angka):\n    tampilkan A\n" + di("f(1)"),
	} {
		if mau, dapat := periksaGo(t, dir, sumber), jalan(sumber); dapat != mau {
			t.Errorf("%q: dapat %q, mau %q", sumber, dapat, mau)
		}
	}

	// Alat-alat NaskahIndo harus bisa memeriksa dirinya sendiri.
	for _, nama := range []string{"lexer.nsk", "parser.nsk", "cek.nsk"} {
		jalur := "../../alat/" + nama
		isi, err := os.ReadFile(jalur)
		if err != nil {
			t.Fatal(err)
		}
		mau := periksaGo(t, "../../alat", string(isi))
		if !strings.HasPrefix(mau, "(") {
			t.Fatalf("%s: checker Go menolak: %s", nama, mau)
		}
		out, err := exec.Command(program, jalur).CombinedOutput()
		if err != nil || string(out) != mau {
			t.Errorf("%s: berbeda (%v): %.400q", nama, err, out)
		}
	}

	// Contoh yang fiturnya sudah didukung harus sama; sisanya dilaporkan apa adanya.
	contoh, _ := filepath.Glob("../../examples/*.nsk")
	didukung := 0
	for _, f := range contoh {
		isi, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		dapat := jalan(string(isi))
		if strings.HasPrefix(dapat, "belum didukung") {
			continue
		}
		didukung++
		if mau := periksaGo(t, dir, string(isi)); dapat != mau {
			t.Errorf("%s: dapat %.400q, mau %.400q", f, dapat, mau)
		}
	}
	t.Logf("%d dari %d contoh sudah didukung", didukung, len(contoh))
}
