package codegen

// teksC berisi kode C untuk mengolah teks dan mata uang.
const teksC = `
static const char *nsk_gabung(const char *a, const char *b) {
    size_t x = strlen(a), y = strlen(b);
    char *s = malloc(x + y + 1);
    if (!s) exit(1);
    memcpy(s, a, x);
    memcpy(s + x, b, y + 1);
    return s;
}
static int64_t nsk_panjang_teks(const char *s) {
    int64_t n = 0;
    for (; *s; s++) n += (*s & 0xC0) != 0x80; /* hitung huruf UTF-8, bukan byte */
    return n;
}
static const char *nsk_teks_t(const char *s) { return s; }
static const char *nsk_teks_l(int x) { return x ? "benar" : "salah"; }
static const char *nsk_teks_g(int64_t x) { return nsk_format(x, "H BBBB TTTT"); }
static const char *nsk_teks_a(int64_t x) {
    char b[64] = {0};
    nsk_tujuan = b;
    nsk_tulis_angka(x);
    nsk_tujuan = NULL;
    return strdup(b);
}
static const char *nsk_teks_d(double x) {
    char b[512] = {0};
    nsk_tujuan = b;
    nsk_tulis_desimal(x, 0);
    nsk_tujuan = NULL;
    return strdup(b);
}
/* Hanya mengatur tampilan, tidak mengubah kurs. */
static const char *nsk_uang(double x, const char *kode) {
    static const char *daftar[][2] = {{"IDR", "Rp"}, {"USD", "US$"}, {"EUR", "€"}, {"GBP", "£"},
        {"JPY", "¥"}, {"SGD", "S$"}, {"MYR", "RM"}};
    if (!strcmp(kode, "IDR")) return nsk_rupiah(x);
    if (!isfinite(x) || fabs(x) >= 1e15) { fputs("uang: angka terlalu besar\n", stderr); exit(1); }
    const char *lambang = NULL;
    for (size_t i = 0; i < sizeof daftar / sizeof daftar[0]; i++)
        if (!strcmp(kode, daftar[i][0])) lambang = daftar[i][1];
    if (!lambang) {
        fprintf(stderr, "mata uang \"%s\" belum dikenal\n", kode);
        exit(1);
    }
    int pecahan = strcmp(kode, "JPY") ? 100 : 1;
    long long n = llround(fabs(x) * pecahan);
    char b[128] = {0};
    if (x < 0 && n) strcat(b, "-");
    strcat(b, lambang);
    nsk_tujuan = b + strlen(b);
    nsk_tulis_angka(n / pecahan);
    if (pecahan == 100) {
        nsk_put(',');
        nsk_put((char)('0' + n % 100 / 10));
        nsk_put((char)('0' + n % 10));
    }
    nsk_tujuan = NULL;
    return strdup(b);
}
`
