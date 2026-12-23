// Perintah naskah adalah compiler NaskahIndo.
package main

import (
	"fmt"
	"os"
)

const versi = "0.0.1"

func main() {
	if len(os.Args) == 2 && os.Args[1] == "versi" {
		fmt.Println("naskah", versi)
		return
	}
	fmt.Fprintln(os.Stderr, "pemakaian: naskah versi")
	os.Exit(1)
}
