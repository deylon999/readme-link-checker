package main

import (
	"errors"
	"fmt"
	"net"
	"os"

	"github.com/deylon999/readme-link-checker/internal/probe"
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

	urls := readme.ExtractURLs(data)
	if len(urls) == 0 {
		fmt.Println("HTTP-ссылок не найдено")
		return
	}

	for _, address := range urls {
		fmt.Println(address)

		_, err := probe.Check(address)
		if err != nil {
			var timeoutErr net.Error
			if errors.As(err, &timeoutErr) && timeoutErr.Timeout() {
				fmt.Println("таймаут")
			} else {
				fmt.Println(err)
			}
			continue
		}
	}
}
