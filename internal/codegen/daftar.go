package codegen

import (
	"fmt"
	"strings"

	"naskahindo/internal/parser"
)

// daftarC berisi kode C untuk tipe daftar.
const daftarC = `
typedef union { int64_t a; double d; const char *t; int l; void *p; } NskNilai;
/* teks: isinya teks yang perlu dihitung pemakaiannya. */
typedef struct { NskNilai *isi; int64_t n, muat; int teks; } NskDaftar;

static NskDaftar *nsk_baru(void) {
    NskDaftar *d = calloc(1, sizeof *d);
    if (!d) exit(1);
    return d;
}
static void nsk_sisip(NskDaftar *d, NskNilai x) {
    nsk_ada(d);
    if (d->n == d->muat) {
        d->muat = d->muat ? d->muat * 2 : 8;
        d->isi = realloc(d->isi, (size_t)d->muat * sizeof *d->isi);
        if (!d->isi) { fputs("memori habis\n", stderr); exit(1); }
    }
    d->isi[d->n++] = x;
}
static void nsk_tambahkan_a(NskDaftar *d, int64_t x) { nsk_sisip(d, (NskNilai){.a = x}); }
static void nsk_tambahkan_d(NskDaftar *d, double x) { nsk_sisip(d, (NskNilai){.d = x}); }
static void nsk_tambahkan_t(NskDaftar *d, const char *x) {
    d->teks = 1;
    nsk_sisip(d, (NskNilai){.t = nsk_pegang(x)});
}
static void nsk_tambahkan_l(NskDaftar *d, int x) { nsk_sisip(d, (NskNilai){.l = x}); }
static void nsk_tambahkan_p(NskDaftar *d, void *x) { nsk_sisip(d, (NskNilai){.p = x}); }
static int64_t nsk_panjang(NskDaftar *d) { nsk_ada(d); return d->n; }
static NskNilai *nsk_ambil(NskDaftar *d, int64_t i, int baris) {
    nsk_ada(d);
    if (i < 0 || i >= d->n) {
        fprintf(stderr, "baris %d: nomor %" PRId64 " di luar daftar (panjang %" PRId64 ")\n", baris, i, d->n);
        exit(1);
    }
    return &d->isi[i];
}
static void nsk_hapus(NskDaftar *d, int64_t i, int baris) {
    nsk_ambil(d, i, baris); /* pastikan nomornya ada */
    if (d->teks) nsk_lepas(d->isi[i].t);
    memmove(d->isi + i, d->isi + i + 1, (size_t)(d->n - i - 1) * sizeof *d->isi);
    d->n--;
}
/* jenis: satu huruf tipe isi, diawali 'n' untuk tiap lapisan daftar di dalamnya. */
static void nsk_tulis_daftar(NskDaftar *d, const char *jenis, int baris) {
    nsk_ada(d);
    putchar('[');
    for (int64_t i = 0; i < d->n; i++) {
        if (i) fputs(", ", stdout);
        NskNilai x = d->isi[i];
        if (*jenis == 'n') nsk_tulis_daftar(x.p, jenis + 1, baris);
        else if (*jenis == 'a') nsk_tulis_angka(x.a);
        else if (*jenis == 'g') nsk_tulis_tanggal(x.a);
        else if (*jenis == 'd') nsk_tulis_desimal(x.d, baris);
        else if (*jenis == 't') printf("\"%s\"", x.t);
        else fputs(x.l ? "benar" : "salah", stdout);
    }
    putchar(']');
}
`

// kolom memilih anggota NskNilai untuk suatu tipe.
func kolom(tipe string) string {
	if k, ada := map[string]string{"angka": "a", "desimal": "d", "teks": "t", "logika": "l", "tanggal": "a"}[tipe]; ada {
		return k
	}
	return "p" // struktur
}

// unsur memberi tipe isi dari "daftar X".
func unsur(tipe string) string { return strings.TrimPrefix(tipe, "daftar ") }

func tipeC(tipe string) string {
	if strings.HasPrefix(tipe, "daftar ") {
		return "NskDaftar *"
	}
	if adalahKamus(tipe) {
		return "NskKamus *"
	}
	if c, ada := map[string]string{"": "void", "angka": "int64_t", "desimal": "double", "teks": "const char *", "logika": "int", "tanggal": "int64_t", "kosong": "void *", "penunjuk": "void *"}[tipe]; ada {
		return c
	}
	return namaStruktur(tipe) + " *"
}

// literal membuat daftar baru dan mengisinya berurutan.
func literal(e *parser.Ekspresi) string {
	n := fmt.Sprintf("nsk_l%p", e)
	var b strings.Builder
	fmt.Fprintf(&b, "({ NskDaftar *%s = nsk_baru(); ", n)
	for _, a := range e.Arg {
		fmt.Fprintf(&b, "nsk_tambahkan_%s(%s, %s); ", kolom(unsur(e.Tipe)), n, ekspresi(a))
	}
	b.WriteString(n + "; })")
	return b.String()
}

// jenisCetak memberi kode isi daftar untuk nsk_tulis_daftar.
func jenisCetak(tipe string) string {
	if strings.HasPrefix(tipe, "daftar ") {
		return "n" + jenisCetak(unsur(tipe))
	}
	if tipe == "tanggal" {
		return "g"
	}
	return kolom(tipe)
}
