package lexer

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

type Jenis string

const (
	Nama      Jenis = "NAMA"
	Kunci     Jenis = "KUNCI"
	Angka     Jenis = "ANGKA"
	Teks      Jenis = "TEKS"
	Simbol    Jenis = "SIMBOL"
	BarisBaru Jenis = "BARIS_BARU"
	Masuk     Jenis = "MASUK"  // indentasi bertambah
	Keluar    Jenis = "KELUAR" // indentasi berkurang
	Akhir     Jenis = "AKHIR"
)

type Token struct {
	Jenis Jenis
	Isi   string
	Baris int
	Kolom int
}

var kataKunci = map[string]bool{}

var polaAngka = regexp.MustCompile(`^([0-9]+|[1-9][0-9]{0,2}(\.[0-9]{3})+)(,[0-9]+)?$`)

func angka(c rune) bool { return c >= '0' && c <= '9' }

func init() {
	for _, k := range strings.Fields("fungsi hasil struktur tampilkan jika atau lainnya ulangi dari sampai selama dan bukan benar salah kosong tunda pakai pustaka tautkan sementara berhenti lewati") {
		kataKunci[k] = true
	}
}

// Pindai mengubah kode sumber menjadi daftar token.
func Pindai(sumber string) ([]Token, error) {
	var hasil []Token
	indentasi := []int{0}
	baris := strings.Split(strings.ReplaceAll(sumber, "\r\n", "\n"), "\n")

	for i, teks := range baris {
		no := i + 1
		kolom := 1
		tambah := func(j Jenis, isi string) { hasil = append(hasil, Token{j, isi, no, kolom}) }
		salah := func(format string, a ...any) error { return &Galat{no, kolom, fmt.Sprintf(format, a...)} }

		isi := strings.TrimLeft(teks, " ")
		if t := strings.TrimSpace(teks); t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		if strings.HasPrefix(isi, "\t") {
			return nil, salah("pakai spasi, bukan tab")
		}

		spasi := len(teks) - len(isi)
		kolom = spasi + 1
		if spasi > indentasi[len(indentasi)-1] {
			indentasi = append(indentasi, spasi)
			tambah(Masuk, "")
		}
		for spasi < indentasi[len(indentasi)-1] {
			indentasi = indentasi[:len(indentasi)-1]
			tambah(Keluar, "")
		}
		if spasi != indentasi[len(indentasi)-1] {
			return nil, salah("indentasi tidak sejajar")
		}

		r := []rune(isi)
		for p := 0; p < len(r); {
			c := r[p]
			awal := p
			kolom = spasi + p + 1
			switch {
			case c == ' ' || c == '\t':
				p++
			case c == '#':
				p = len(r)
			case unicode.IsLetter(c) || c == '_':
				for p < len(r) && (unicode.IsLetter(r[p]) || unicode.IsDigit(r[p]) || r[p] == '_') {
					p++
				}
				kata := string(r[awal:p])
				if kataKunci[kata] {
					tambah(Kunci, kata)
				} else {
					tambah(Nama, kata)
				}
			case angka(c):
				// Titik = pemisah ribuan, koma = desimal (keduanya harus diapit digit).
				for p < len(r) && (angka(r[p]) || ((r[p] == '.' || r[p] == ',') && p+1 < len(r) && angka(r[p+1]))) {
					p++
				}
				tulisan := string(r[awal:p])
				if !polaAngka.MatchString(tulisan) {
					return nil, salah("angka %q salah; desimal pakai koma (2,5), titik untuk ribuan (1.000), pemisah daftar pakai koma lalu spasi", tulisan)
				}
				tambah(Angka, strings.ReplaceAll(strings.ReplaceAll(tulisan, ".", ""), ",", "."))
			case c == '"':
				p++
				var isiTeks []rune
				for p < len(r) && r[p] != '"' {
					// \n baris baru, \r kembali ke awal, \t tab, \" kutip, \\ garis miring. Lainnya apa adanya.
					if r[p] == '\\' && p+1 < len(r) {
						if g, ada := map[rune]rune{'n': '\n', 't': '\t', 'r': '\r', '"': '"', '\\': '\\'}[r[p+1]]; ada {
							isiTeks = append(isiTeks, g)
							p += 2
							continue
						}
					}
					isiTeks = append(isiTeks, r[p])
					p++
				}
				if p == len(r) {
					return nil, salah("teks belum ditutup dengan tanda kutip")
				}
				tambah(Teks, string(isiTeks))
				p++
			default:
				if p+1 < len(r) {
					switch dua := string(r[p : p+2]); dua {
					case "==", "!=", "<=", ">=", "->", "+=", "-=", "*=", "/=", "%=":
						tambah(Simbol, dua)
						p += 2
						continue
					}
				}
				if !strings.ContainsRune("+-*/%=<>():,.[]", c) {
					return nil, salah("karakter %q tidak dikenal", c)
				}
				tambah(Simbol, string(c))
				p++
			}
		}
		kolom = spasi + len(r) + 1
		tambah(BarisBaru, "")
	}

	for range indentasi[1:] {
		hasil = append(hasil, Token{Keluar, "", len(baris), 1})
	}
	return append(hasil, Token{Akhir, "", len(baris), 1}), nil
}
