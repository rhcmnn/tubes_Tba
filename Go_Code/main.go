package main

import (
	"fmt"
	"os"
)

func main() {
	filename := "example.cpp"

	data, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println("Gagal membaca file:", err)
		return
	}

	tokens := Split(string(data))
	diterima := true

	fmt.Println("=== Hasil Pengecekan File:", filename, "===")
	for i, tok := range tokens {
		tokenType := ClassifyToken(tok)
		fmt.Printf("%d. %-12s -> %s\n", i+1, tok, tokenType)
		if tokenType == TokenInvalid {
			diterima = false
		}
	}

	fmt.Println("\nStatus File:", func() string {
		if diterima {
			return "DITERIMA (semua token valid)"
		}
		return "DITOLAK (ditemukan TokenInvalid)"
	}())
}
