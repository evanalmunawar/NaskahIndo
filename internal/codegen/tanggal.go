package codegen

// tanggalC berisi kode C untuk tanggal dan format. Tanggal disimpan sebagai TTTTBBHH.
const tanggalC = `
static const char *nsk_bulan[] = {"Januari", "Februari", "Maret", "April", "Mei", "Juni",
    "Juli", "Agustus", "September", "Oktober", "November", "Desember"};

static int64_t nsk_tanggal(int64_t h, int64_t b, int64_t t) {
    static const int hari[] = {31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31};
    int sah = t >= 1 && t <= 9999 && b >= 1 && b <= 12 && h >= 1;
    if (sah) {
        int kabisat = (t % 4 == 0 && t % 100 != 0) || t % 400 == 0;
        sah = h <= hari[b - 1] + (b == 2 && kabisat);
    }
    if (!sah) {
        fprintf(stderr, "tanggal tidak sah: %" PRId64 "-%" PRId64 "-%" PRId64 "\n", h, b, t);
        exit(1);
    }
    return t * 10000 + b * 100 + h;
}
static int64_t nsk_sekarang(void) {
    time_t w = time(NULL);
    struct tm *x = localtime(&w);
    return nsk_tanggal(x->tm_mday, x->tm_mon + 1, x->tm_year + 1900);
}
/* Nomor urut hari, untuk menghitung selisih. */
static int64_t nsk_urut(int64_t x) {
    int64_t t = x / 10000, b = x / 100 % 100, h = x % 100;
    if (b <= 2) { t--; b += 12; }
    return 365 * t + t / 4 - t / 100 + t / 400 + (153 * (b - 3) + 2) / 5 + h;
}
static int64_t nsk_selisih_hari(int64_t a, int64_t b) { return nsk_urut(b) - nsk_urut(a); }
static void nsk_tulis_tanggal(int64_t x) {
    printf("%d %s %d", (int)(x % 100), nsk_bulan[x / 100 % 100 - 1], (int)(x / 10000));
}
static const char *nsk_format(int64_t x, const char *pola) {
    int h = (int)(x % 100), b = (int)(x / 100 % 100), t = (int)(x / 10000);
    char hasil[512];
    size_t n = 0;
    if (strlen(pola) > 40) { fputs("pola format terlalu panjang\n", stderr); exit(1); }
    for (const char *p = pola; *p;) {
        char c = *p;
        size_t l = 1, sisa = sizeof hasil - n;
        if (c != 'H' && c != 'B' && c != 'T') { hasil[n++] = *p++; continue; }
        while (p[l] == c) l++;
        if (c == 'H' && l <= 2) n += (size_t)snprintf(hasil + n, sisa, "%0*d", (int)l, h);
        else if (c == 'B' && l <= 2) n += (size_t)snprintf(hasil + n, sisa, "%0*d", (int)l, b);
        else if (c == 'B' && l == 4) n += (size_t)snprintf(hasil + n, sisa, "%s", nsk_bulan[b - 1]);
        else if (c == 'T' && l == 4) n += (size_t)snprintf(hasil + n, sisa, "%04d", t);
        else if (c == 'T' && l == 2) n += (size_t)snprintf(hasil + n, sisa, "%02d", t % 100);
        else { fprintf(stderr, "pola format tidak dikenal: %.*s\n", (int)l, p); exit(1); }
        p += l;
    }
    hasil[n] = '\0';
    return strdup(hasil);
}
static const char *nsk_rupiah(double x) {
    if (!isfinite(x) || fabs(x) >= 1e15) { fputs("rupiah: angka terlalu besar\n", stderr); exit(1); }
    long long sen = llround(fabs(x) * 100);
    char angka[32], hasil[64];
    int p = snprintf(angka, sizeof angka, "%lld", sen / 100), n = 0;
    if (x < 0 && sen) hasil[n++] = '-';
    hasil[n++] = 'R';
    hasil[n++] = 'p';
    for (int i = 0; i < p; i++) {
        if (i && (p - i) % 3 == 0) hasil[n++] = '.';
        hasil[n++] = angka[i];
    }
    hasil[n] = '\0';
    if (sen % 100) snprintf(hasil + n, sizeof hasil - (size_t)n, ",%02lld", sen % 100);
    return strdup(hasil);
}
`
