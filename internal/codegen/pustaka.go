package codegen

// Teks dari C disalin, karena bisa NULL atau ditimpa oleh panggilan berikutnya.
const pustakaC = `
static inline const char *nsk_salin(const char *s) {
    char *baru = strdup(s ? s : "");
    if (!baru) exit(1);
    return baru;
}
`

// hasilC menyesuaikan nilai dari fungsi C dengan tipe NaskahIndo.
func hasilC(tipe, panggil string) string {
	switch tipe {
	case "teks":
		return "nsk_salin(" + panggil + ")"
	case "logika":
		return "(" + panggil + " != 0)"
	case "angka":
		return "((int64_t)" + panggil + ")"
	case "desimal":
		return "((double)" + panggil + ")"
	case "penunjuk":
		// sizeof(*p) membuat compiler C menolak fungsi yang ternyata tidak mengembalikan pointer.
		return "({ __auto_type nsk_p = " + panggil + "; (void)sizeof(*nsk_p); (void *)nsk_p; })"
	}
	return panggil
}
