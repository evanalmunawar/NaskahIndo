package compiler

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestJalankan(t *testing.T) {
	kasus := [][2]string{
		{"2 + 3 * 4", "14"},
		{"7 / 2", "3,5"},
		{"10 / 2", "5"},
		{"2,5 * 2", "5"},
		{"1,222226", "1,22223"},
		{"1,222222", "1,22222"},
		{"1,222225", "1,22223"},
		{"0,1 + 0,2", "0,3"},
		{"9,999999", "10"},
		{"0 - 0,000001", "0"},
		{"-0,000005", "-0,00001"},
		{"1.000 * 1.000", "1.000.000"},
		{"1.234.567,5", "1.234.567,5"},
		{`"a\b 100%?"`, `a\b 100%?`},
	}
	sumber, mau := "fungsi utama():\n", ""
	for _, k := range kasus {
		sumber += "    tampilkan " + k[0] + "\n"
		mau += k[1] + "\n"
	}
	program := filepath.Join(t.TempDir(), "uji.exe")
	if err := Bangun(sumber, program); err != nil {
		t.Fatal(err)
	}
	keluaran, err := exec.Command(program).Output()
	if err != nil {
		t.Fatal(err)
	}
	if string(keluaran) != mau {
		t.Fatalf("dapat %q", keluaran)
	}
}

func TestDitolak(t *testing.T) {
	for _, isi := range []string{`"a" + 1`, "5,0 % 2", "1.5", "0.500", "1,2,3", "(1 + 2", "1 2", "x"} {
		if _, err := KeC("fungsi utama():\n    tampilkan " + isi + "\n"); err == nil {
			t.Errorf("harusnya ditolak: %s", isi)
		}
	}
}

func TestVariabel(t *testing.T) {
	sumber := "fungsi utama():\n    nama = \"Budi\"\n    x = 10\n    x = x + 5\n    y = 2,5\n    y = x\n    tampilkan nama\n    tampilkan x\n    tampilkan y / 2\n"
	program := filepath.Join(t.TempDir(), "var.exe")
	if err := Bangun(sumber, program); err != nil {
		t.Fatal(err)
	}
	keluaran, err := exec.Command(program).Output()
	if err != nil {
		t.Fatal(err)
	}
	if string(keluaran) != "Budi\n15\n7,5\n" {
		t.Fatalf("dapat %q", keluaran)
	}
	for _, isi := range []string{"x = x + 1", "x = 1\n    x = \"a\"", "x = 1\n    x = x / 2", "tampilkan y"} {
		if _, err := KeC("fungsi utama():\n    " + isi + "\n"); err == nil {
			t.Errorf("harusnya ditolak: %s", isi)
		}
	}
}

func TestJika(t *testing.T) {
	sumber := `fungsi utama():
    nilai = 75
    pesan = "?"
    jika nilai >= 90:
        pesan = "A"
    atau jika nilai >= 70 dan bukan salah:
        pesan = "B"
        jika 0,1 + 0,2 == 0,3:
            tampilkan "pas"
    lainnya:
        pesan = "C"
    tampilkan pesan
    tampilkan pesan == "B" atau nilai < 0
`
	program := filepath.Join(t.TempDir(), "jika.exe")
	if err := Bangun(sumber, program); err != nil {
		t.Fatal(err)
	}
	keluaran, err := exec.Command(program).Output()
	if err != nil {
		t.Fatal(err)
	}
	if string(keluaran) != "pas\nB\nbenar\n" {
		t.Fatalf("dapat %q", keluaran)
	}
	for _, isi := range []string{"jika 1:\n        tampilkan 1", "jika benar:\n        a = 1\n    tampilkan a", "tampilkan 1 < 2 < 3", "tampilkan 1 == \"1\""} {
		if _, err := KeC("fungsi utama():\n    " + isi + "\n"); err == nil {
			t.Errorf("harusnya ditolak: %s", isi)
		}
	}
}

func TestUlang(t *testing.T) {
	sumber := `fungsi utama():
    total = 0
    ulangi i dari 1 sampai 100:
        total = total + i
    tampilkan total
    x = 3
    selama x > 0:
        ulangi i dari x sampai 3:
            tampilkan i
        x = x - 1
    ulangi i dari 5 sampai 1:
        tampilkan "tidak muncul"
`
	program := filepath.Join(t.TempDir(), "ulang.exe")
	if err := Bangun(sumber, program); err != nil {
		t.Fatal(err)
	}
	keluaran, err := exec.Command(program).Output()
	if err != nil {
		t.Fatal(err)
	}
	if string(keluaran) != "5.050\n3\n2\n3\n1\n2\n3\n" {
		t.Fatalf("dapat %q", keluaran)
	}
	for _, isi := range []string{"ulangi i dari 1 sampai 2,5:\n        tampilkan i", "ulangi i dari 1 sampai 2:\n        tampilkan i\n    tampilkan i", "selama 1:\n        tampilkan 1"} {
		if _, err := KeC("fungsi utama():\n    " + isi + "\n"); err == nil {
			t.Errorf("harusnya ditolak: %s", isi)
		}
	}
}

func TestFungsi(t *testing.T) {
	sumber := `fungsi utama():
    sapa("Budi")
    tampilkan tambah(1, 5)
    tampilkan tambah(1,5, 2)
    tampilkan faktorial(5)
    tampilkan cetak(1) + cetak(2)

fungsi sapa(nama: teks):
    tampilkan nama

fungsi tambah(a: desimal, b: desimal) -> desimal:
    hasil a + b

fungsi faktorial(n: angka) -> angka:
    jika n <= 1:
        hasil 1
    lainnya:
        hasil n * faktorial(n - 1)

fungsi cetak(n: angka) -> angka:
    tampilkan n
    hasil n
`
	program := filepath.Join(t.TempDir(), "fungsi.exe")
	if err := Bangun(sumber, program); err != nil {
		t.Fatal(err)
	}
	keluaran, err := exec.Command(program).Output()
	if err != nil {
		t.Fatal(err)
	}
	if string(keluaran) != "Budi\n6\n3,5\n120\n1\n2\n3\n" {
		t.Fatalf("dapat %q", keluaran)
	}
	for _, isi := range []string{"tampilkan x()", "a = utama()", "hasil 1", "utama(1)", "tampilkan 1\nfungsi f() -> angka:\n    tampilkan 1"} {
		if _, err := KeC("fungsi utama():\n    " + isi + "\n"); err == nil {
			t.Errorf("harusnya ditolak: %s", isi)
		}
	}
}

func TestMasukan(t *testing.T) {
	sumber := `fungsi utama():
    nama = tanya_teks("")
    a = tanya_angka("")
    b = tanya_desimal("")
    tampilkan nama
    tampilkan a + b
    tampilkan acak(7, 7)
`
	program := filepath.Join(t.TempDir(), "masukan.exe")
	if err := Bangun(sumber, program); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(program)
	c.Stdin = strings.NewReader("Budi\n1.5\n1.000\n2,5\n")
	keluaran, err := c.Output()
	if err != nil {
		t.Fatal(err)
	}
	mau := "Itu bukan angka bulat, coba lagi.\nBudi\n1.002,5\n7\n"
	if string(keluaran) != mau {
		t.Fatalf("dapat %q", keluaran)
	}
}

func TestDaftar(t *testing.T) {
	sumber := `fungsi utama():
    d = [3, 1, 2]
    tambahkan(d, 1.000)
    d[0] = d[0] * 10
    tampilkan d
    tampilkan panjang(d)
    tampilkan jumlah(d)
    nama = daftar(teks)
    tambahkan(nama, "Budi")
    tampilkan nama
    tampilkan [1, 2,5]

fungsi jumlah(d: daftar angka) -> angka:
    t = 0
    ulangi i dari 0 sampai panjang(d) - 1:
        t = t + d[i]
    hasil t
`
	program := filepath.Join(t.TempDir(), "daftar.exe")
	if err := Bangun(sumber, program); err != nil {
		t.Fatal(err)
	}
	keluaran, err := exec.Command(program).Output()
	if err != nil {
		t.Fatal(err)
	}
	mau := "[30, 1, 2, 1.000]\n4\n1.033\n[\"Budi\"]\n[1, 2,5]\n"
	if string(keluaran) != mau {
		t.Fatalf("dapat %q", keluaran)
	}
	for _, isi := range []string{"d = []", "d = [1, \"a\"]", "d = [1]\n    d[0] = 2,5", "d = [1]\n    tampilkan d == d", "tampilkan panjang(1)"} {
		if _, err := KeC("fungsi utama():\n    " + isi + "\n"); err == nil {
			t.Errorf("harusnya ditolak: %s", isi)
		}
	}
	if err := Bangun("fungsi utama():\n    d = [1]\n    tampilkan d[1]\n", program); err != nil {
		t.Fatal(err)
	}
	if exec.Command(program).Run() == nil {
		t.Error("nomor di luar daftar harusnya gagal")
	}
}

func TestStruktur(t *testing.T) {
	sumber := `struktur Pemain:
    nama: teks
    skor: desimal
    tas: daftar teks

fungsi utama():
    p = Pemain("Budi", 80, daftar(teks))
    naik(p)
    tambahkan(p.tas, "pedang")
    tampilkan p.nama
    tampilkan p.skor
    tampilkan p.tas
    tim = [p, Pemain("Ani", 2,5, ["peta"])]
    tim[1].skor = tim[1].skor + tim[0].skor
    tampilkan tim[1].skor
    tim[0] = tim[1]
    tampilkan tim[0].tas[0]

fungsi naik(p: Pemain):
    p.skor = p.skor + 10
`
	program := filepath.Join(t.TempDir(), "struktur.exe")
	if err := Bangun(sumber, program); err != nil {
		t.Fatal(err)
	}
	keluaran, err := exec.Command(program).Output()
	if err != nil {
		t.Fatal(err)
	}
	mau := "Budi\n90\n[\"pedang\"]\n92,5\npeta\n"
	if string(keluaran) != mau {
		t.Fatalf("dapat %q", keluaran)
	}
	awal := "struktur A:\n    x: angka\nfungsi utama():\n    a = A(1)\n    "
	for _, isi := range []string{"tampilkan a", "tampilkan a.y", "a.x = \"b\"", "tampilkan a == a", "b = A()", "b = daftar(B)"} {
		if _, err := KeC(awal + isi + "\n"); err == nil {
			t.Errorf("harusnya ditolak: %s", isi)
		}
	}
}

func TestMemori(t *testing.T) {
	kepala := "struktur A:\n    x: angka\nfungsi ambil() -> angka:\n    a = A(7)\n    tunda bebaskan(a)\n    d = [a.x]\n    tunda bebaskan(d)\n    hasil d[0]\nfungsi utama():\n    "
	program := filepath.Join(t.TempDir(), "memori.exe")
	if err := Bangun(kepala+"tampilkan ambil()\n    d = [1]\n    bebaskan(d)\n", program); err != nil {
		t.Fatal(err)
	}
	if keluaran, err := exec.Command(program).Output(); err != nil || string(keluaran) != "7\n" {
		t.Fatalf("dapat %q, %v", keluaran, err)
	}
	for _, isi := range []string{"a = A(1)\n    bebaskan(a)\n    tampilkan a.x", "d = [1]\n    bebaskan(d)\n    bebaskan(d)"} {
		if err := Bangun(kepala+isi+"\n", program); err != nil {
			t.Fatal(err)
		}
		if exec.Command(program).Run() == nil {
			t.Errorf("harusnya gagal saat jalan: %s", isi)
		}
	}
	for _, isi := range []string{"x = 1\n    bebaskan(x)", "tunda tampilkan 1", "y = bebaskan(1)"} {
		if _, err := KeC(kepala + isi + "\n"); err == nil {
			t.Errorf("harusnya ditolak: %s", isi)
		}
	}
}

func TestTanggal(t *testing.T) {
	sumber := `fungsi utama():
    a = tanggal(3, 1, 2026)
    b = tanggal(1, 3, 2028)
    tampilkan a
    tampilkan format(a, "HH/BB/TTTT")
    tampilkan format(a, "H BBBB TT")
    tampilkan selisih_hari(tanggal(28, 2, 2028), b)
    tampilkan a < b
    tampilkan [a]
    tampilkan rupiah(2.500.000)
    tampilkan rupiah(0 - 1.500,5)
`
	program := filepath.Join(t.TempDir(), "tanggal.exe")
	if err := Bangun(sumber, program); err != nil {
		t.Fatal(err)
	}
	keluaran, err := exec.Command(program).Output()
	if err != nil {
		t.Fatal(err)
	}
	mau := "3 Januari 2026\n03/01/2026\n3 Januari 26\n2\nbenar\n[3 Januari 2026]\nRp2.500.000\n-Rp1.500,50\n"
	if string(keluaran) != mau {
		t.Fatalf("dapat %q", keluaran)
	}
	if err := Bangun("fungsi utama():\n    tampilkan tanggal(31, 2, 2026)\n", program); err != nil {
		t.Fatal(err)
	}
	if exec.Command(program).Run() == nil {
		t.Error("31 Februari harusnya ditolak")
	}
}

func TestTeks(t *testing.T) {
	sumber := `fungsi utama():
    nama = "Budi"
    tampilkan "Halo, " + nama + "!"
    tampilkan "Total: " + teks(12.500) + " / " + teks(2,5) + " " + teks(1 < 2)
    tampilkan teks(tanggal(1, 1, 2027))
    tampilkan panjang("café")
    tampilkan uang(1.234,5, "USD")
    tampilkan uang(1.500, "JPY")
    tampilkan uang(0 - 0,05, "EUR")
    tampilkan uang(5.000, "IDR")
`
	program := filepath.Join(t.TempDir(), "teks.exe")
	if err := Bangun(sumber, program); err != nil {
		t.Fatal(err)
	}
	keluaran, err := exec.Command(program).Output()
	if err != nil {
		t.Fatal(err)
	}
	mau := "Halo, Budi!\nTotal: 12.500 / 2,5 benar\n1 Januari 2027\n4\nUS$1.234,50\n¥1.500\n-€0,05\nRp5.000\n"
	if string(keluaran) != mau {
		t.Fatalf("dapat %q", keluaran)
	}
}

func TestFile(t *testing.T) {
	sumber := `fungsi utama():
    f = "data.txt"
    tampilkan ada_file(f)
    tulis_file(f, "Budi\n")
    tambah_file(f, teks(12.500) + "\n")
    d = baca_baris(f)
    tampilkan d[0]
    tampilkan angka(d[1]) + 1
    tampilkan desimal("2,5") * 2
    tampilkan panjang(baca_file(f))
    tampilkan "kata \"kutip\""
`
	folder := t.TempDir()
	program := filepath.Join(folder, "file.exe")
	if err := Bangun(sumber, program); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(program)
	c.Dir = folder
	keluaran, err := c.Output()
	if err != nil {
		t.Fatal(err)
	}
	mau := "salah\nBudi\n12.501\n5\n12\nkata \"kutip\"\n"
	if string(keluaran) != mau {
		t.Fatalf("dapat %q", keluaran)
	}
}

func TestModul(t *testing.T) {
	folder := t.TempDir()
	tulis := func(nama, isi string) string {
		jalur := filepath.Join(folder, nama)
		if err := os.WriteFile(jalur, []byte(isi), 0o644); err != nil {
			t.Fatal(err)
		}
		return jalur
	}
	utama := tulis("main.nsk", "pakai a\npakai b\nfungsi utama():\n    tampilkan dua()\n")
	tulis("a.nsk", "pakai b\nfungsi dua() -> angka:\n    hasil satu() + satu()\n")
	tulis("b.nsk", "pakai a\nfungsi satu() -> angka:\n    hasil 1\n")
	program := filepath.Join(folder, "modul.exe")
	if err := BangunBerkas(utama, program); err != nil {
		t.Fatal(err)
	}
	if keluaran, err := exec.Command(program).Output(); err != nil || string(keluaran) != "2\n" {
		t.Fatalf("dapat %q, %v", keluaran, err)
	}
	tulis("b.nsk", "fungsi satu() -> angka:\n    hasil \"x\"\n")
	if err := BangunBerkas(utama, program); err == nil || !strings.HasPrefix(err.Error(), "b.nsk:") {
		t.Fatalf("harusnya error di b.nsk, dapat %v", err)
	}
}

func TestGrafis(t *testing.T) {
	if _, err := exec.LookPath("sdl2-config"); err != nil {
		t.Skip("SDL2 belum terpasang")
	}
	sumber := `fungsi utama():
    jendela("uji", 100, 100)
    ulangi i dari 1 sampai 3:
        jika berjalan() dan bukan tombol("kiri"):
            bersihkan("hitam")
            kotak(i, 1,5, 10, 10, "merah")
            judul("Skor " + teks(i))
            perbarui()
    tampilkan "selesai"
`
	program := filepath.Join(t.TempDir(), "grafis.exe")
	if err := Bangun(sumber, program); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(program)
	c.Env = append(os.Environ(), "SDL_VIDEODRIVER=dummy")
	if keluaran, err := c.CombinedOutput(); err != nil || string(keluaran) != "selesai\n" {
		t.Fatalf("dapat %q, %v", keluaran, err)
	}
}

func TestKosong(t *testing.T) {
	kepala := "struktur Simpul:\n    nilai: angka\n    lanjut: Simpul\n\n"
	jalankan := func(isi string) (string, error) {
		program := filepath.Join(t.TempDir(), "kosong.exe")
		if err := Bangun(kepala+isi, program); err != nil {
			return "", err
		}
		keluaran, err := exec.Command(program).CombinedOutput()
		return string(keluaran), err
	}

	keluaran, err := jalankan(`fungsi cari() -> Simpul:
    hasil kosong

fungsi utama():
    p = Simpul(10, Simpul(20, kosong))
    selama p != kosong:
        tampilkan p.nilai
        p = p.lanjut
    tampilkan cari() == kosong
    p = Simpul(1, kosong)
    p.lanjut = kosong
    tampilkan kosong != p
`)
	if err != nil || keluaran != "10\n20\nbenar\nbenar\n" {
		t.Fatalf("dapat %q, %v", keluaran, err)
	}

	keluaran, err = jalankan("fungsi utama():\n    p = Simpul(1, kosong)\n    tampilkan p.lanjut.nilai\n")
	if err == nil || !strings.Contains(keluaran, "baris 7: struktur ini kosong") {
		t.Fatalf("dapat %q, %v", keluaran, err)
	}

	for _, isi := range []string{
		"x = kosong",
		"x = 1\n    x = kosong",
		"x = [kosong]",
		"tampilkan kosong",
		"tampilkan kosong == kosong",
		"tampilkan 1 == kosong",
		"p = Simpul(kosong, kosong)",
	} {
		if _, err := jalankan("fungsi utama():\n    " + isi + "\n"); err == nil {
			t.Fatalf("harusnya ditolak: %s", isi)
		}
	}
}
