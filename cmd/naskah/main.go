// Perintah naskah adalah compiler NaskahIndo.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"naskahindo/internal/compiler"
	"naskahindo/internal/lexer"
)

const versi = "0.0.17"

const pemakaian = "pemakaian: naskah versi | naskah token|bangun file.nsk | naskah jalan file.nsk [argumen...]"

func main() {
	if len(os.Args) == 2 && os.Args[1] == "versi" {
		fmt.Println("naskah", versi)
		return
	}
	// Hanya 'jalan' yang menerima argumen tambahan untuk program.
	if len(os.Args) < 3 || len(os.Args) > 3 && os.Args[1] != "jalan" {
		cek(errors.New(pemakaian))
	}
	perintah, berkas := os.Args[1], os.Args[2]
	sumber, err := os.ReadFile(berkas)
	cek(err)

	nama := strings.TrimSuffix(filepath.Base(berkas), ".nsk")
	if runtime.GOOS == "windows" {
		nama += ".exe"
	}

	switch perintah {
	case "token":
		token, err := lexer.Pindai(string(sumber))
		cek(err)
		for _, t := range token {
			fmt.Printf("%3d  %-10s %s\n", t.Baris, t.Jenis, t.Isi)
		}
	case "bangun":
		if filepath.Ext(berkas) != ".nsk" {
			cek(errors.New("nama file harus berakhiran .nsk"))
		}
		cek(compiler.BangunBerkas(berkas, nama))
		fmt.Println("jadi:", nama)
	case "jalan":
		folder, err := os.MkdirTemp("", "naskah")
		cek(err)
		program := filepath.Join(folder, nama)
		err = compiler.BangunBerkas(berkas, program)
		if err == nil {
			c := exec.Command(program, os.Args[3:]...)
			c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
			err = c.Run()
		}
		os.RemoveAll(folder)
		cek(err)
	default:
		cek(errors.New(pemakaian))
	}
}

func cek(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
