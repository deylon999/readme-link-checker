package main

import (
	"fmt"
	"os"

	"github.com/deylon999/readme-link-checker/internal/readme"
)

func main() {
	if len(os.Args) != 3 || os.Args[1] != "check" {
		fmt.Fprintln(os.Stderr, "Запусти так: linkcheck check <путь к файлу>")
		os.Exit(1)
	}

	path := os.Args[2]
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Не удалось прочитать файл:", err)
		os.Exit(1)
	}

	for _, address := range readme.ExtractURLs(data) {
		fmt.Println(address)
	}
}
