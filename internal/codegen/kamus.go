package codegen

import (
	"fmt"
	"strings"

	"naskahindo/internal/parser"
)

// kamusC: isi disimpan berurutan di dua daftar, tabel sidik untuk mencari cepat.
const kamusC = `
typedef struct {
    NskDaftar kunci, nilai;
    int teks; /* kuncinya teks */
    int64_t *tabel; /* nomor isi + 1; 0 berarti kosong */
    size_t muat;
} NskKamus;

static NskKamus *nsk_kamus_baru(int teks, int nilai_teks) {
    NskKamus *k = calloc(1, sizeof *k);
    if (!k) exit(1);
    k->teks = k->kunci.teks = teks;
    k->nilai.teks = nilai_teks;
    return k;
}
/* Petak tempat kunci berada, atau petak kosong untuk menaruhnya. */
static size_t nsk_petak(NskKamus *k, NskNilai x) {
    uint64_t h = 1469598103934665603u;
    if (k->teks)
        for (const unsigned char *p = (const unsigned char *)x.t; *p; p++) h = (h ^ *p) * 1099511628211u;
    else
        h = (uint64_t)x.a * 11400714819323198485u;
    size_t i = (size_t)(h ^ (h >> 32)) & (k->muat - 1);
    for (;; i = (i + 1) & (k->muat - 1)) {
        int64_t n = k->tabel[i];
        if (!n || (k->teks ? !strcmp(k->kunci.isi[n - 1].t, x.t) : k->kunci.isi[n - 1].a == x.a)) return i;
    }
}
static void nsk_susun(NskKamus *k, size_t muat) {
    free(k->tabel);
    k->muat = muat;
    k->tabel = calloc(muat, sizeof *k->tabel);
    if (!k->tabel) exit(1);
    for (int64_t i = 0; i < k->kunci.n; i++) k->tabel[nsk_petak(k, k->kunci.isi[i])] = i + 1;
}
static int64_t nsk_cari_kunci(NskKamus *k, NskNilai x) {
    nsk_ada(k);
    return k->muat ? k->tabel[nsk_petak(k, x)] - 1 : -1;
}
static void nsk_pasang(NskKamus *k, NskNilai x, NskNilai v) {
    int64_t i = nsk_cari_kunci(k, x);
    if (i >= 0) {
        if (k->nilai.teks) nsk_ganti_teks(&k->nilai.isi[i].t, v.t);
        else k->nilai.isi[i] = v;
        return;
    }
    if (k->kunci.teks) nsk_pegang(x.t);
    if (k->nilai.teks) nsk_pegang(v.t);
    nsk_sisip(&k->kunci, x);
    nsk_sisip(&k->nilai, v);
    if ((size_t)k->kunci.n * 2 > k->muat) nsk_susun(k, k->muat ? k->muat * 2 : 16);
    else k->tabel[nsk_petak(k, x)] = k->kunci.n;
}
static int64_t nsk_wajib_ada(NskKamus *k, NskNilai x, int baris) {
    int64_t i = nsk_cari_kunci(k, x);
    if (i >= 0) return i;
    if (k->teks) fprintf(stderr, "baris %d: kunci \"%s\" tidak ada di kamus\n", baris, x.t);
    else fprintf(stderr, "baris %d: kunci %" PRId64 " tidak ada di kamus\n", baris, x.a);
    exit(1);
}
static NskNilai *nsk_baca_kunci(NskKamus *k, NskNilai x, int baris) {
    int64_t i = nsk_wajib_ada(k, x, baris);
    return &k->nilai.isi[i];
}
static void nsk_buang(NskKamus *k, NskNilai x, int baris) {
    int64_t i = nsk_wajib_ada(k, x, baris);
    nsk_hapus(&k->kunci, i, baris);
    nsk_hapus(&k->nilai, i, baris);
    nsk_susun(k, k->muat);
}
static int64_t nsk_jumlah_kunci(NskKamus *k) { nsk_ada(k); return k->kunci.n; }
static NskDaftar *nsk_daftar_kunci(NskKamus *k) {
    nsk_ada(k);
    NskDaftar *d = nsk_baru();
    d->teks = k->teks;
    for (int64_t i = 0; i < k->kunci.n; i++) {
        if (d->teks) nsk_pegang(k->kunci.isi[i].t);
        nsk_sisip(d, k->kunci.isi[i]);
    }
    return d;
}
static void nsk_hapus_kamus(NskKamus *k) {
    if (k) {
        for (int64_t i = 0; i < k->kunci.n; i++) {
            if (k->kunci.teks) nsk_lepas(k->kunci.isi[i].t);
            if (k->nilai.teks) nsk_lepas(k->nilai.isi[i].t);
        }
        free(k->kunci.isi);
        free(k->nilai.isi);
        free(k->tabel);
        free(k);
    }
}
static void nsk_tunda_kamus(NskKamus ***p) {
    nsk_hapus_kamus(**p);
    **p = NULL;
}
`

func adalahKamus(t string) bool { return strings.HasPrefix(t, "kamus ") }

// nilaiKamus membungkus nilai C menjadi NskNilai.
func nilaiKamus(tipe, c string) string { return fmt.Sprintf("(NskNilai){.%s = %s}", kolom(tipe), c) }

// kamusBaru membuat kamus kosong.
func kamusBaru(e *parser.Ekspresi) string {
	bagian := strings.Fields(e.Tipe) // "kamus", kunci, nilai
	teks := map[bool]int{true: 1}
	return fmt.Sprintf("nsk_kamus_baru(%d, %d)", teks[bagian[1] == "teks"], teks[bagian[2] == "teks"])
}

// bawaanKamus menulis panjang, ada, hapus, dan kunci. nama berisi argumen yang sudah dihitung.
func bawaanKamus(e *parser.Ekspresi, nama []string) string {
	switch e.Isi {
	case "panjang":
		return "nsk_jumlah_kunci(" + nama[0] + ")"
	case "kunci":
		return "nsk_daftar_kunci(" + nama[0] + ")"
	}
	x := nilaiKamus(e.Arg[1].Tipe, nama[1])
	if e.Isi == "ada" {
		return fmt.Sprintf("(nsk_cari_kunci(%s, %s) >= 0)", nama[0], x)
	}
	return fmt.Sprintf("nsk_buang(%s, %s, %d)", nama[0], x, e.Baris)
}
