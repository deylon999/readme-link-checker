package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"

	"github.com/deylon999/readme-link-checker/internal/config"
	"github.com/deylon999/readme-link-checker/internal/probe"
	"github.com/deylon999/readme-link-checker/internal/readme"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] != "check" {
		fmt.Fprintln(os.Stderr, "Запусти так: linkcheck check [--timeout 5s] <путь к файлу>")
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка конфигурации:", err)
		os.Exit(1)
	}

	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.DurationVar(&cfg.Timeout, "timeout", cfg.Timeout, "таймаут HTTP-запроса")

	if err := fs.Parse(os.Args[2:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		os.Exit(1)
	}

	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "Запусти так: linkcheck check [--timeout 5s] <путь к файлу>")
		os.Exit(1)
	}

	if err := cfg.Validate(); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка конфигурации:", err)
		os.Exit(1)
	}

	path := fs.Arg(0)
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

	checker := probe.New(cfg.Timeout)
	for _, address := range urls {
		fmt.Println(address)

		status, finalURL, err := checker.Check(ctx, address)

		if err != nil {
			var timeoutErr net.Error
			if errors.As(err, &timeoutErr) && timeoutErr.Timeout() {
				fmt.Println("таймаут")
			} else if errors.Is(err, context.Canceled) {
				break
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
