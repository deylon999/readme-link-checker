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

		status, finalURL, err := probe.Check(address)

		if err != nil {
			var timeoutErr net.Error
			if errors.As(err, &timeoutErr) && timeoutErr.Timeout() {
				fmt.Println("таймаут")
			} else {
				fmt.Println(err)
			}
			continue
		}

		if finalURL != address {
			fmt.Printf("   --> %s\n", finalURL)
		}

		switch {
		case status >= 200 && status <= 299:
			fmt.Println("открывается")
		case status == 404:
			fmt.Println("страница не найдена")
		case status == 401 || status == 403:
			fmt.Println("доступ ограничен")
		case status == 429:
			fmt.Println("слишком много запросов")
		case status >= 500 && status <= 599:
			fmt.Println("ошибка сайта")
		default:
			fmt.Printf("Статус ответа: %d\n\n", status)
		}
	}
}
