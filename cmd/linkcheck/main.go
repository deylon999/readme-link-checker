package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 || os.Args[1] != "check" {
		fmt.Fprintln(os.Stderr, "Запусти так: linkcheck check <путь к файлу>")
		os.Exit(1)
	}

	path := os.Args[2]
	fmt.Println("Файл для проверки:", path)
}
