// Perintah naskah adalah compiler NaskahIndo.
package main

import (
	"fmt"
	"os"

	"naskahindo/internal/lexer"
)

const versi = "0.0.2"

func main() {
	switch {
	case len(os.Args) == 2 && os.Args[1] == "versi":
		fmt.Println("naskah", versi)
	case len(os.Args) == 3 && os.Args[1] == "token":
		sumber, err := os.ReadFile(os.Args[2])
		cek(err)
		token, err := lexer.Pindai(string(sumber))
		cek(err)
		for _, t := range token {
			fmt.Printf("%3d  %-10s %s\n", t.Baris, t.Jenis, t.Isi)
		}
	default:
		cek(fmt.Errorf("pemakaian: naskah versi | naskah token file.nsk"))
	}
}

func cek(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
