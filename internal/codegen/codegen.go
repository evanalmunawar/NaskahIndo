package codegen

import (
	"fmt"
	"strings"

	"naskahindo/internal/parser"
)

const awal = `#include <errno.h>
#include <inttypes.h>
#include <math.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

static void nsk_cek_nol(int nol, int baris) {
    if (nol) {
        fprintf(stderr, "baris %d: pembagian dengan nol\n", baris);
        exit(1);
    }
}
/* Hitungan 'angka' yang melewati batas 64-bit dihentikan, bukan dibiarkan salah. */
static void nsk_cek_luap(int luap, int baris) {
    if (luap) {
        fprintf(stderr, "baris %d: hasil hitungan angka terlalu besar\n", baris);
        exit(1);
    }
}
static int64_t nsk_tambah_angka(int64_t a, int64_t b, int baris) {
    int64_t h;
    nsk_cek_luap(__builtin_add_overflow(a, b, &h), baris);
    return h;
}
static int64_t nsk_kurang_angka(int64_t a, int64_t b, int baris) {
    int64_t h;
    nsk_cek_luap(__builtin_sub_overflow(a, b, &h), baris);
    return h;
}
static int64_t nsk_kali_angka(int64_t a, int64_t b, int baris) {
    int64_t h;
    nsk_cek_luap(__builtin_mul_overflow(a, b, &h), baris);
    return h;
}
static void nsk_cek_langkah(int64_t langkah, int baris) {
    if (langkah == 0) {
        fprintf(stderr, "baris %d: 'langkah' tidak boleh 0\n", baris);
        exit(1);
    }
}
static double nsk_bagi(double a, double b, int baris) {
    nsk_cek_nol(b == 0, baris);
    return a / b;
}
static int64_t nsk_sisa(int64_t a, int64_t b, int baris) {
    nsk_cek_nol(b == 0, baris);
    return b == -1 ? 0 : a % b; /* INT64_MIN % -1 membuat program crash di C */
}

/* Angka ditulis ke layar, atau ke nsk_tujuan bila sedang dibuat jadi teks. */
static char *nsk_tujuan = NULL;
static void nsk_put(char c) {
    if (nsk_tujuan) *nsk_tujuan++ = c;
    else putchar(c);
}
/* Cetak bilangan bulat (deretan digit) dengan titik tiap tiga angka. */
static void nsk_ribuan(const char *d, int n) {
    for (int i = 0; i < n; i++) {
        if (i > 0 && (n - i) % 3 == 0) nsk_put('.');
        nsk_put(d[i]);
    }
}
static void nsk_tulis_angka(int64_t x) {
    char s[32];
    snprintf(s, sizeof s, "%" PRId64, x);
    const char *d = s;
    if (*d == '-') nsk_put(*d++);
    nsk_ribuan(d, (int)strlen(d));
}
/* Maksimal 5 angka di belakang koma, angka ke-6 >= 5 dibulatkan ke atas. */
static void nsk_tulis_desimal(double x, int baris) {
    if (!isfinite(x)) {
        fprintf(stderr, "baris %d: angka terlalu besar\n", baris);
        exit(1);
    }
    char s[40], b[400];
    snprintf(s, sizeof s, "%.14e", fabs(x)); /* 15 angka penting */
    int pos = atoi(strchr(s, 'e') + 1) + 1;  /* jumlah digit sebelum koma */
    memmove(s + 1, s + 2, 14);               /* buang titik */
#define DIGIT(k) ((k) >= 0 && (k) < 15 ? s[k] : '0')
    int n = 0;
    b[n++] = '0'; /* tempat simpanan */
    for (int k = pos > 0 ? 0 : pos - 1; k < pos + 5; k++) b[n++] = DIGIT(k);
    if (DIGIT(pos + 5) >= '5') {
        int i = n - 1;
        while (b[i] == '9') b[i--] = '0';
        b[i]++;
    }
#undef DIGIT
    int bulat = n - 5, awal = 0, akhir = n;
    while (awal < bulat - 1 && b[awal] == '0') awal++;
    while (akhir > bulat && b[akhir - 1] == '0') akhir--;
    if (x < 0 && strspn(b, "0") < (size_t)n) nsk_put('-');
    nsk_ribuan(b + awal, bulat - awal);
    if (akhir > bulat) nsk_put(',');
    for (int i = bulat; i < akhir; i++) nsk_put(b[i]);
}

/* Bandingkan desimal dengan toleransi, agar 0,1 + 0,2 == 0,3. */
static int nsk_banding(double a, double b) {
    double skala = fmax(fabs(a), fabs(b));
    if (a == b || fabs(a - b) <= skala * 1e-12) return 0;
    return a < b ? -1 : 1;
}
`

// isiStruktur menyimpan nama C anggota tiap struktur.
var isiStruktur map[string][]string

// Hasilkan mengubah Program yang sudah diperiksa menjadi kode C.
func Hasilkan(p *parser.Program) string {
	var b strings.Builder
	if p.Grafis {
		b.WriteString(TandaGrafis)
	}
	b.WriteString(awal)
	for _, l := range p.Pustaka {
		fmt.Fprintf(&b, "#include <%s>\n", l.Header)
	}
	b.WriteString(pustakaC)
	b.WriteString(memoriC)
	b.WriteString(teksOtomatisC)
	b.WriteString(tanggalC)
	b.WriteString(teksC)
	b.WriteString(daftarC)
	b.WriteString(potonganC)
	b.WriteString(kamusC)
	b.WriteString(tundaDaftarC)
	definisi(&b, p.Struktur)
	anggota := map[string][]string{}
	for _, s := range p.Struktur {
		for _, a := range s.Isi {
			anggota[s.Nama] = append(anggota[s.Nama], namaAnggota(a.Nama))
		}
	}
	isiStruktur = anggota
	b.WriteString(bawaan)
	b.WriteString(fileC)
	if p.Grafis {
		b.WriteString(grafisC)
	}
	utama := 0
	kepala := make([]string, len(p.Fungsi))
	for i, f := range p.Fungsi {
		if f.Nama == "utama" {
			utama = i
		}
		var param []string
		for _, a := range f.Param {
			param = append(param, fmt.Sprintf("%s nsk_v%d", tipeC(a.Tipe), a.Nomor))
		}
		if len(param) == 0 {
			param = []string{"void"}
		}
		kepala[i] = fmt.Sprintf("static %s nsk_f%d(%s)", tipeC(f.Hasil), i, strings.Join(param, ", "))
		b.WriteString(kepala[i] + ";\n")
	}
	for i, f := range p.Fungsi {
		b.WriteString(kepala[i] + " {\n")
		b.WriteString("    size_t nsk_tanda = nsk_banyak; (void)nsk_tanda;\n")
		for _, a := range f.Param {
			if a.Tipe == "teks" {
				fmt.Fprintf(&b, "    nsk_pegang(nsk_v%d);\n    const char **nsk_j%d __attribute__((cleanup(nsk_lepas_param))) = &nsk_v%d;\n", a.Nomor, a.Nomor, a.Nomor)
			}
		}
		blok(&b, f.Isi)
		b.WriteString("}\n")
	}
	fmt.Fprintf(&b, "int main(int argc, char **argv) {\n    nsk_argc = argc;\n    nsk_argv = argv;\n    srand((unsigned)time(NULL));\n    nsk_f%d();\n    return 0;\n}\n", utama)
	return b.String()
}

// labelLewati adalah tujuan 'lewati' di perulangan terdalam; kosong berarti cukup 'continue'.
var labelLewati string

func blok(b *strings.Builder, daftar []*parser.Perintah) {
	for _, c := range daftar {
		e := c.Nilai
		switch {
		case c.Jenis == "berhenti":
			b.WriteString("    break;\n")
		case c.Jenis == "lewati" && labelLewati == "":
			b.WriteString("    continue;\n")
		case c.Jenis == "lewati":
			fmt.Fprintf(b, "    goto %s;\n", labelLewati)
		case c.Jenis == "sementara":
			// Teks sudah diurus otomatis; blok ini hanya membatasi nama variabel.
			b.WriteString("    {\n")
			blok(b, c.Maka)
			b.WriteString("    }\n")
		case c.Jenis == "jika":
			fmt.Fprintf(b, "    if (%s) {\n", ekspresi(e))
			blok(b, c.Maka)
			b.WriteString("    } else {\n")
			blok(b, c.Lain)
			b.WriteString("    }\n")
		case c.Jenis == "panggil" && e.Isi == "bebaskan":
			bebaskan(b, c)
		case c.Jenis == "panggil":
			fmt.Fprintf(b, "    %s;\n", ekspresi(e))
		case c.Jenis == "hasil":
			fmt.Fprintf(b, "    return %s;\n", titip(e.Tipe, ekspresi(e)))
		case c.Jenis == "selama":
			fmt.Fprintf(b, "    while (%s) {\n", ekspresi(e))
			luar := labelLewati
			labelLewati = ""
			b.WriteString("    nsk_bersih(nsk_tanda);\n")
			blok(b, c.Maka)
			labelLewati = luar
			b.WriteString("    }\n")
		case c.Jenis == "ulangi_dalam":
			ulangiDalam(b, c)
		case c.Jenis == "ulangi":
			// Batas dihitung sekali; keluar sebelum pencacah bisa meluap.
			n := c.Nomor
			fmt.Fprintf(b, "    {\n    int64_t nsk_a%d = %s, nsk_b%d = %s;\n", n, ekspresi(e), n, ekspresi(c.Sampai))
			if c.Langkah == nil {
				fmt.Fprintf(b, "    if (nsk_a%d <= nsk_b%d) for (int64_t nsk_i%d = nsk_a%d;; nsk_i%d++) {\n", n, n, n, n, n)
			} else {
				fmt.Fprintf(b, "    int64_t nsk_l%d = %s;\n    nsk_cek_langkah(nsk_l%d, %d);\n", n, ekspresi(c.Langkah), n, c.Nilai.Baris)
				fmt.Fprintf(b, "    if (nsk_l%d > 0 ? nsk_a%d <= nsk_b%d : nsk_a%d >= nsk_b%d) for (int64_t nsk_i%d = nsk_a%d;;) {\n", n, n, n, n, n, n, n)
			}
			fmt.Fprintf(b, "    int64_t nsk_v%d = nsk_i%d;\n", n, n)
			// 'continue' akan melewati pemeriksaan batas, jadi 'lewati' melompat ke sini.
			luar := labelLewati
			labelLewati = fmt.Sprintf("nsk_lewat%d", n)
			b.WriteString("    { nsk_bersih(nsk_tanda);\n")
			blok(b, c.Maka)
			b.WriteString("    }\n")
			fmt.Fprintf(b, "    %s:;\n", labelLewati)
			labelLewati = luar
			if c.Langkah == nil {
				fmt.Fprintf(b, "    if (nsk_i%d == nsk_b%d) break;\n    }\n    }\n", n, n)
			} else {
				// Berhenti bila lompatan berikutnya melewati batas atau meluap.
				fmt.Fprintf(b, "    if (__builtin_add_overflow(nsk_i%d, nsk_l%d, &nsk_i%d) || (nsk_l%d > 0 ? nsk_i%d > nsk_b%d : nsk_i%d < nsk_b%d)) break;\n    }\n    }\n", n, n, n, n, n, n, n, n)
			}
		case c.Jenis == "isi":
			jenis := ""
			if c.Baru {
				jenis = tipeC(e.Tipe) + " "
			}
			switch {
			case e.Tipe == "teks" && c.Baru:
				fmt.Fprintf(b, "    const char *nsk_v%d __attribute__((cleanup(nsk_lepas_var))) = nsk_pegang(%s);\n", c.Nomor, ekspresi(e))
			case e.Tipe == "teks" && bagianSambung(e, c.Nomor) != nil:
				for _, x := range bagianSambung(e, c.Nomor) {
					fmt.Fprintf(b, "    nsk_sambung_teks(&nsk_v%d, %s);\n", c.Nomor, ekspresi(x))
				}
			case e.Tipe == "teks":
				fmt.Fprintf(b, "    nsk_ganti_teks(&nsk_v%d, %s);\n", c.Nomor, ekspresi(e))
			default:
				fmt.Fprintf(b, "    %snsk_v%d = %s;\n", jenis, c.Nomor, ekspresi(e))
			}
		case c.Jenis == "isi_bagian":
			t := c.Target
			fmt.Fprintf(b, "    { %s nsk_n = %s; ", tipeC(t.Tipe), titip(t.Tipe, ekspresi(e)))
			if t.Op != "anggota" && adalahKamus(t.Kiri.Tipe) {
				fmt.Fprintf(b, "NskKamus *nsk_d = %s; %s nsk_i = %s; nsk_pasang(nsk_d, %s, %s); }\n",
					ekspresi(t.Kiri), tipeC(t.Kanan.Tipe), titip(t.Kanan.Tipe, ekspresi(t.Kanan)), nilaiKamus(t.Kanan.Tipe, "nsk_i"), nilaiKamus(t.Tipe, "nsk_n"))
			} else if t.Op == "anggota" {
				if t.Tipe == "teks" {
					fmt.Fprintf(b, "nsk_ganti_teks(&(%s), nsk_n); }\n", anggotaC(t))
				} else {
					fmt.Fprintf(b, "%s = nsk_n; }\n", anggotaC(t))
				}
			} else if t.Tipe == "teks" {
				fmt.Fprintf(b, "NskDaftar *nsk_d = %s; int64_t nsk_i = %s; nsk_ganti_teks(&nsk_ambil(nsk_d, nsk_i, %d)->t, nsk_n); }\n",
					ekspresi(t.Kiri), ekspresi(t.Kanan), t.Baris)
			} else {
				fmt.Fprintf(b, "NskDaftar *nsk_d = %s; int64_t nsk_i = %s; nsk_ambil(nsk_d, nsk_i, %d)->%s = nsk_n; }\n",
					ekspresi(t.Kiri), ekspresi(t.Kanan), t.Baris, kolom(t.Tipe))
			}
		case strings.HasPrefix(e.Tipe, "daftar "):
			fmt.Fprintf(b, "    nsk_tulis_daftar(%s, \"%s\", %d); putchar(10);\n", ekspresi(e), jenisCetak(unsur(e.Tipe)), e.Baris)
		case e.Tipe == "tanggal":
			fmt.Fprintf(b, "    nsk_tulis_tanggal(%s); putchar(10);\n", ekspresi(e))
		case e.Tipe == "angka":
			fmt.Fprintf(b, "    nsk_tulis_angka(%s); putchar(10);\n", ekspresi(e))
		case e.Tipe == "desimal":
			fmt.Fprintf(b, "    nsk_tulis_desimal(%s, %d); putchar(10);\n", ekspresi(e), e.Baris)
		case e.Tipe == "logika":
			fmt.Fprintf(b, "    puts(%s ? \"benar\" : \"salah\");\n", ekspresi(e))
		default:
			fmt.Fprintf(b, "    puts(%s);\n", ekspresi(e))
		}
		b.WriteString("    nsk_bersih(nsk_tanda);\n")
	}
}

// bagianSambung mengenali "s = s + a + b" (termasuk "s += a") dan memberi a, b.
// Hasilnya nil bila bentuknya lain.
func bagianSambung(e *parser.Ekspresi, nomor int) []*parser.Ekspresi {
	var bagian []*parser.Ekspresi
	for e.Op == "+" && e.Tipe == "teks" {
		bagian = append([]*parser.Ekspresi{e.Kanan}, bagian...)
		e = e.Kiri
	}
	if len(bagian) == 0 || e.Op != "var" || e.Nomor != nomor {
		return nil
	}
	// Pada "s + a + s", s yang kedua harus berisi nilai lama.
	for _, x := range bagian {
		if len(bagian) > 1 && memakai(x, nomor) {
			return nil
		}
	}
	return bagian
}

func memakai(e *parser.Ekspresi, nomor int) bool {
	if e == nil {
		return false
	}
	for _, a := range e.Arg {
		if memakai(a, nomor) {
			return true
		}
	}
	return e.Op == "var" && e.Nomor == nomor || memakai(e.Kiri, nomor) || memakai(e.Kanan, nomor)
}

// ekspresi menulis kode C. C tidak menjamin urutan hitung, jadi bila ada
// pemanggilan fungsi, nilainya disimpan dulu satu per satu dari kiri.
func ekspresi(e *parser.Ekspresi) string {
	switch e.Op {
	case "nihil":
		return "NULL"
	case "daftar":
		return literal(e)
	case "buat":
		return buat(e, isiStruktur[e.Tipe])
	case "anggota":
		return anggotaC(e)
	case "kosong":
		return "nsk_baru()"
	case "kamus_baru":
		return kamusBaru(e)
	case "var":
		return fmt.Sprintf("nsk_v%d", e.Nomor)
	case "angka":
		// Buang nol di depan agar C tidak membacanya sebagai oktal.
		s := strings.TrimLeft(e.Isi, "0")
		if s == "" {
			s = "0"
		}
		return "INT64_C(" + s + ")"
	case "desimal":
		return e.Isi
	case "teks":
		return teks(e.Isi)
	case "logika":
		if e.Isi == "benar" {
			return "1"
		}
		return "0"
	case "negatif":
		if e.Tipe == "angka" {
			return fmt.Sprintf("nsk_kurang_angka(0, %s, %d)", ekspresi(e.Kiri), e.Baris)
		}
		return "(-" + ekspresi(e.Kiri) + ")"
	case "bukan":
		return "(!" + ekspresi(e.Kiri) + ")"
	}
	if e.Op == "panggil" {
		var simpan strings.Builder
		var nama []string
		for i, a := range e.Arg {
			n := fmt.Sprintf("nsk_t%d_%p", i, a)
			nilai := titip(a.Tipe, ekspresi(a))
			fmt.Fprintf(&simpan, "%s %s = %s; ", tipeC(a.Tipe), n, nilai)
			nama = append(nama, n)
		}
		if e.Isi == "hapus" {
			nama = append(nama, fmt.Sprint(e.Baris)) // untuk pesan error
		}
		fungsi := fmt.Sprintf("nsk_f%d", e.Nomor)
		if e.Nomor < 0 {
			fungsi = "nsk_" + e.Isi // fungsi bawaan
		}
		if e.Nomor == -2 {
			fungsi = e.Isi // fungsi C
		}
		if e.Isi == "tambahkan" {
			fungsi += "_" + kolom(unsur(e.Arg[0].Tipe))
		}
		if e.Isi == "teks" {
			fungsi += "_" + jenisCetak(e.Arg[0].Tipe)
		}
		if e.Isi == "panjang" && e.Arg[0].Tipe == "teks" {
			fungsi = "nsk_panjang_teks"
		}
		panggil := fungsi + "(" + strings.Join(nama, ", ") + ")"
		if e.Nomor == -1 && len(e.Arg) > 0 && adalahKamus(e.Arg[0].Tipe) {
			panggil = bawaanKamus(e, nama)
		}
		if e.Nomor == -2 {
			panggil = hasilC(e.Tipe, panggil)
		}
		if teksBaru(e) {
			panggil = "nsk_catat(" + panggil + ")"
		}
		if len(nama) == 0 {
			return panggil
		}
		return "({ " + simpan.String() + panggil + "; })"
	}
	a, b := ekspresi(e.Kiri), ekspresi(e.Kanan)
	if e.Op != "dan" && e.Op != "atau" && (adaPanggil(e.Kiri) || adaPanggil(e.Kanan)) {
		x, y := fmt.Sprintf("nsk_x%p", e), fmt.Sprintf("nsk_y%p", e)
		return fmt.Sprintf("({ %s %s = %s; %s %s = %s; %s; })", tipeC(e.Kiri.Tipe), x, titip(e.Kiri.Tipe, a), tipeC(e.Kanan.Tipe), y, titip(e.Kanan.Tipe, b), operasi(e, x, y))
	}
	return operasi(e, a, b)
}

func adaPanggil(e *parser.Ekspresi) bool {
	return e != nil && (e.Op == "panggil" || e.Op == "buat" || e.Op == "daftar" || adaPanggil(e.Kiri) || adaPanggil(e.Kanan))
}

func operasi(e *parser.Ekspresi, a, b string) string {
	if e.Tipe == "angka" {
		if f, ada := map[string]string{"+": "tambah", "-": "kurang", "*": "kali"}[e.Op]; ada {
			return fmt.Sprintf("nsk_%s_angka(%s, %s, %d)", f, a, b, e.Baris)
		}
	}
	switch e.Op {
	case "+":
		if e.Tipe == "teks" {
			return "nsk_catat(nsk_gabung(" + a + ", " + b + "))"
		}
	case "indeks":
		if e.Kiri.Tipe == "teks" {
			return fmt.Sprintf("nsk_catat(nsk_huruf(%s, %s, %d))", a, b, e.Baris)
		}
		x := fmt.Sprintf("nsk_ambil(%s, %s, %d)->%s", a, b, e.Baris, kolom(e.Tipe))
		if adalahKamus(e.Kiri.Tipe) {
			x = fmt.Sprintf("nsk_baca_kunci(%s, %s, %d)->%s", a, nilaiKamus(e.Kanan.Tipe, b), e.Baris, kolom(e.Tipe))
		}
		if kolom(e.Tipe) == "p" {
			return "((" + tipeC(e.Tipe) + ")" + x + ")"
		}
		return x
	case "/":
		return fmt.Sprintf("nsk_bagi((double)%s, (double)%s, %d)", a, b, e.Baris)
	case "%":
		return fmt.Sprintf("nsk_sisa(%s, %s, %d)", a, b, e.Baris)
	case "dan":
		return "(" + a + " && " + b + ")"
	case "atau":
		return "(" + a + " || " + b + ")"
	case "==", "!=", "<", ">", "<=", ">=":
		if e.Kiri.Tipe == "teks" {
			return fmt.Sprintf("(strcmp(%s, %s) %s 0)", a, b, e.Op)
		}
		if e.Kiri.Tipe == "desimal" || e.Kanan.Tipe == "desimal" {
			return fmt.Sprintf("(nsk_banding(%s, %s) %s 0)", a, b, e.Op)
		}
	}
	return "(" + a + " " + e.Op + " " + b + ")"
}

// teks menulis literal string C yang aman.
func teks(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, c := range []byte(s) {
		if c >= 32 && c < 127 && c != '\\' && c != '"' && c != '?' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "\\%03o", c)
		}
	}
	b.WriteByte('"')
	return b.String()
}
