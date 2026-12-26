package codegen

import "naskahindo/internal/parser"

// teksOtomatisC menghitung berapa tempat yang memakai tiap teks buatan program.
// Teks yang tidak tercatat (tulisan langsung di kode) dibiarkan saja.
const teksOtomatisC = `
/* panjang dan muat hanya terisi (muat > 0) untuk teks yang pernah disambung di tempat. */
typedef struct NskCatatan { const char *s; size_t pakai; struct NskCatatan *lanjut; size_t panjang, muat; } NskCatatan;
static NskCatatan **nsk_tabel = NULL;
static size_t nsk_muat_tabel = 0, nsk_jumlah_teks = 0;
/* Teks yang ditahan sampai perintah yang sedang berjalan selesai. */
static const char **nsk_tahanan = NULL;
static size_t nsk_banyak = 0, nsk_muat = 0;

static size_t nsk_sidik(const void *p, size_t muat) {
    return (size_t)(((uint64_t)(uintptr_t)p * 11400714819323198485u) >> 32) & (muat - 1);
}
static NskCatatan **nsk_cari(const char *s) {
    if (!nsk_muat_tabel) return NULL;
    NskCatatan **c = &nsk_tabel[nsk_sidik(s, nsk_muat_tabel)];
    while (*c && (*c)->s != s) c = &(*c)->lanjut;
    return *c ? c : NULL;
}
static void nsk_perbesar(void) {
    size_t muat = nsk_muat_tabel ? nsk_muat_tabel * 2 : 256;
    NskCatatan **baru = calloc(muat, sizeof *baru);
    if (!baru) exit(1);
    for (size_t i = 0; i < nsk_muat_tabel; i++)
        for (NskCatatan *c = nsk_tabel[i], *l; c; c = l) {
            l = c->lanjut;
            size_t j = nsk_sidik(c->s, muat);
            c->lanjut = baru[j];
            baru[j] = c;
        }
    free(nsk_tabel);
    nsk_tabel = baru;
    nsk_muat_tabel = muat;
}
/* Daftarkan teks yang baru dibuat, belum ada pemakainya. */
static const char *nsk_daftarkan(const char *s) {
    if (nsk_jumlah_teks >= nsk_muat_tabel) nsk_perbesar();
    NskCatatan *c = malloc(sizeof *c);
    if (!c) exit(1);
    size_t i = nsk_sidik(s, nsk_muat_tabel);
    *c = (NskCatatan){s, 0, nsk_tabel[i], 0, 0};
    nsk_tabel[i] = c;
    nsk_jumlah_teks++;
    return s;
}
static inline const char *nsk_pegang(const char *s) {
    NskCatatan **c = s ? nsk_cari(s) : NULL;
    if (c) (*c)->pakai++;
    return s;
}
static void nsk_lepas(const char *s) {
    NskCatatan **c = s ? nsk_cari(s) : NULL;
    if (!c || --(*c)->pakai) return;
    NskCatatan *buang = *c;
    *c = buang->lanjut;
    free(buang);
    free((void *)s);
    nsk_jumlah_teks--;
}
static const char *nsk_titip(const char *s) {
    if (!s || !nsk_cari(s)) return s;
    if (nsk_banyak == nsk_muat) {
        nsk_muat = nsk_muat ? nsk_muat * 2 : 64;
        nsk_tahanan = realloc(nsk_tahanan, nsk_muat * sizeof *nsk_tahanan);
        if (!nsk_tahanan) exit(1);
    }
    nsk_tahanan[nsk_banyak++] = nsk_pegang(s);
    return s;
}
static inline const char *nsk_catat(const char *s) { return nsk_titip(nsk_daftarkan(s)); }
static inline void nsk_bersih(size_t tanda) {
    while (nsk_banyak > tanda) nsk_lepas(nsk_tahanan[--nsk_banyak]);
}
/* Isi tempat penyimpanan teks: pegang yang baru dulu, baru lepas yang lama. */
static inline void nsk_ganti_teks(const char **tempat, const char *s) {
    nsk_pegang(s);
    nsk_lepas(*tempat);
    *tempat = s;
}
static inline void nsk_lepas_var(const char **p) { nsk_lepas(*p); }
static inline void nsk_lepas_param(const char ***p) { nsk_lepas(**p); }
`

// potonganC ditulis sesudah daftarC karena memakai NskDaftar.
const potonganC = `
/* Untuk pisah dan baca_baris: teks baru yang langsung masuk daftar. */
static void nsk_tambahkan_potongan(NskDaftar *d, const char *s) {
    nsk_tambahkan_t(d, nsk_daftarkan(s));
}
`

// titip menahan teks yang harus tetap hidup selama bagian lain perintah dihitung.
func titip(tipe, c string) string {
	if tipe == "teks" {
		return "nsk_titip(" + c + ")"
	}
	return c
}

// teksBaru benar bila pemanggilan fungsi ini membuat teks baru di memori.
func teksBaru(e *parser.Ekspresi) bool {
	if e.Tipe != "teks" || e.Nomor >= 0 {
		return false // fungsi buatan pengguna sudah mengurus teksnya sendiri
	}
	// teks(teks) dan teks(logika) tidak membuat apa-apa.
	return e.Isi != "teks" || e.Arg[0].Tipe != "teks" && e.Arg[0].Tipe != "logika"
}
