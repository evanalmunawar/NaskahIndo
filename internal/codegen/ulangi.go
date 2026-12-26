package codegen

import (
	"fmt"
	"strings"

	"naskahindo/internal/parser"
)

// ulangiDalam menulis "ulangi x dalam d" untuk daftar dan kamus.
func ulangiDalam(b *strings.Builder, c *parser.Perintah) {
	d, n := c.Nilai, c.Nomor
	kamus := adalahKamus(d.Tipe)
	var tipe string
	if kamus {
		tipe = strings.Fields(d.Tipe)[1]
	} else {
		tipe = unsur(d.Tipe)
	}

	b.WriteString("    {\n")
	// Variabel dibaca langsung, agar 'bebaskan' di dalam perulangan ketahuan.
	wadah := ekspresi(d)
	if d.Op != "var" {
		nama := fmt.Sprintf("nsk_w%d", n)
		bersih := ""
		// Daftar yang baru dibuat hanya untuk perulangan ini dibebaskan sesudahnya.
		if !kamus && (d.Op == "daftar" || d.Op == "panggil" && d.Nomor == -1) {
			bersih = " __attribute__((cleanup(nsk_lepas_wadah)))"
		}
		fmt.Fprintf(b, "    %s%s%s = %s;\n", tipeC(d.Tipe), nama, bersih, wadah)
		wadah = nama
	}
	daftar, jumlah := wadah, fmt.Sprintf("nsk_panjang(%s)", wadah)
	if kamus {
		daftar, jumlah = fmt.Sprintf("(&%s->kunci)", wadah), fmt.Sprintf("nsk_jumlah_kunci(%s)", wadah)
	}
	// Panjang diperiksa tiap putaran, karena isinya bisa bertambah atau berkurang.
	fmt.Fprintf(b, "    for (int64_t nsk_i%d = 0; nsk_i%d < %s; nsk_i%d++) {\n", n, n, jumlah, n)
	b.WriteString("    nsk_bersih(nsk_tanda);\n")
	x := fmt.Sprintf("%s->isi[nsk_i%d].%s", daftar, n, kolom(tipe))
	if tipe == "teks" {
		fmt.Fprintf(b, "    const char *nsk_v%d __attribute__((cleanup(nsk_lepas_var))) = nsk_pegang(%s);\n", n, x)
	} else {
		fmt.Fprintf(b, "    %s nsk_v%d = %s;\n", tipeC(tipe), n, x)
	}
	luar := labelLewati
	labelLewati = "" // 'continue' sudah cukup
	blok(b, c.Maka)
	labelLewati = luar
	b.WriteString("    }\n    }\n")
}
