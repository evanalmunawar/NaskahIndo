package codegen

import (
	"fmt"
	"strings"

	"naskahindo/internal/parser"
)

const awal = `#include <inttypes.h>
#include <math.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

static void nsk_cek_nol(int nol, int baris) {
    if (nol) {
        fprintf(stderr, "baris %d: pembagian dengan nol\n", baris);
        exit(1);
    }
}
static double nsk_bagi(double a, double b, int baris) {
    nsk_cek_nol(b == 0, baris);
    return a / b;
}
static int64_t nsk_sisa(int64_t a, int64_t b, int baris) {
    nsk_cek_nol(b == 0, baris);
    return a % b;
}

/* Cetak bilangan bulat (deretan digit) dengan titik tiap tiga angka. */
static void nsk_ribuan(const char *d, int n) {
    for (int i = 0; i < n; i++) {
        if (i > 0 && (n - i) % 3 == 0) putchar('.');
        putchar(d[i]);
    }
}
static void nsk_tulis_angka(int64_t x) {
    char s[32];
    snprintf(s, sizeof s, "%" PRId64, x);
    const char *d = s;
    if (*d == '-') putchar(*d++);
    nsk_ribuan(d, (int)strlen(d));
    putchar('\n');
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
    if (x < 0 && strspn(b, "0") < (size_t)n) putchar('-');
    nsk_ribuan(b + awal, bulat - awal);
    if (akhir > bulat) printf(",%.*s", akhir - bulat, b + bulat);
    putchar('\n');
}

/* Bandingkan desimal dengan toleransi, agar 0,1 + 0,2 == 0,3. */
static int nsk_banding(double a, double b) {
    double skala = fmax(fabs(a), fabs(b));
    if (a == b || fabs(a - b) <= skala * 1e-12) return 0;
    return a < b ? -1 : 1;
}

int main(void) {
`

// Hasilkan mengubah Program yang sudah diperiksa menjadi kode C.
func Hasilkan(p *parser.Program) string {
	var b strings.Builder
	b.WriteString(awal)
	blok(&b, p.Perintah)
	b.WriteString("    return 0;\n}\n")
	return b.String()
}

func blok(b *strings.Builder, daftar []*parser.Perintah) {
	for _, c := range daftar {
		e := c.Nilai
		switch {
		case c.Jenis == "jika":
			fmt.Fprintf(b, "    if (%s) {\n", ekspresi(e))
			blok(b, c.Maka)
			b.WriteString("    } else {\n")
			blok(b, c.Lain)
			b.WriteString("    }\n")
		case c.Jenis == "selama":
			fmt.Fprintf(b, "    while (%s) {\n", ekspresi(e))
			blok(b, c.Maka)
			b.WriteString("    }\n")
		case c.Jenis == "ulangi":
			// Batas dihitung sekali; keluar sebelum pencacah bisa meluap.
			n := c.Nomor
			fmt.Fprintf(b, "    {\n    int64_t nsk_a%d = %s, nsk_b%d = %s;\n", n, ekspresi(e), n, ekspresi(c.Sampai))
			fmt.Fprintf(b, "    if (nsk_a%d <= nsk_b%d) for (int64_t nsk_i%d = nsk_a%d;; nsk_i%d++) {\n", n, n, n, n, n)
			fmt.Fprintf(b, "    int64_t nsk_v%d = nsk_i%d;\n", n, n)
			blok(b, c.Maka)
			fmt.Fprintf(b, "    if (nsk_i%d == nsk_b%d) break;\n    }\n    }\n", n, n)
		case c.Jenis == "isi":
			jenis := ""
			if c.Baru {
				jenis = map[string]string{"angka": "int64_t ", "desimal": "double ", "teks": "const char *", "logika": "int "}[e.Tipe]
			}
			fmt.Fprintf(b, "    %snsk_v%d = %s;\n", jenis, c.Nomor, ekspresi(e))
		case e.Tipe == "angka":
			fmt.Fprintf(b, "    nsk_tulis_angka(%s);\n", ekspresi(e))
		case e.Tipe == "desimal":
			fmt.Fprintf(b, "    nsk_tulis_desimal(%s, %d);\n", ekspresi(e), e.Baris)
		case e.Tipe == "logika":
			fmt.Fprintf(b, "    puts(%s ? \"benar\" : \"salah\");\n", ekspresi(e))
		default:
			fmt.Fprintf(b, "    puts(%s);\n", ekspresi(e))
		}
	}
}

func ekspresi(e *parser.Ekspresi) string {
	switch e.Op {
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
		return "(-" + ekspresi(e.Kiri) + ")"
	case "bukan":
		return "(!" + ekspresi(e.Kiri) + ")"
	}
	a, b := ekspresi(e.Kiri), ekspresi(e.Kanan)
	switch e.Op {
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
