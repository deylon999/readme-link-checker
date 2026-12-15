package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"sync"

	"github.com/deylon999/readme-link-checker/internal/config"
	"github.com/deylon999/readme-link-checker/internal/probe"
	"github.com/deylon999/readme-link-checker/internal/readme"
)

type result struct {
	status   int
	finalURL string
	err      error
}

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

	results := make([]Result, len(urls))
	sem := make(chan struct{}, cfg.Parallel)
	var wg sync.WaitGroup

	for i, address := range urls {
		wg.Add(1)
		go func(i int, address string) {
			defer wg.Done()

			sem <- struct{}{}
			defer func() { <-sem }()

			status, finalURL, err := checker.Check(ctx, address)
			results[i] = Result{status: status, finalURL: finalURL, err: err}
		}(i, address)
	}

	wg.Wait()

	for i, address := range urls {
		fmt.Println(address)

		r := results[i]
		if r.err != nil {
			var timeoutErr net.Error
			if errors.As(r.err, &timeoutErr) && timeoutErr.Timeout() {
				fmt.Println("таймаут")
			} else if errors.Is(r.err, context.Canceled) {
				break
			} else {
				fmt.Println(r.err)
			}
			continue
		}

		if r.finalURL != address {
			fmt.Printf("   --> %s\n", r.finalURL)
		}

		switch {
		case r.status >= 200 && r.status <= 299:
			fmt.Println("открывается")
		case r.status == 404:
			fmt.Println("страница не найдена")
		case r.status == 401 || r.status == 403:
			fmt.Println("доступ ограничен")
		case r.status == 429:
			fmt.Println("слишком много запросов")
		case r.status >= 500 && r.status <= 599:
			fmt.Println("ошибка сайта")
		default:
			fmt.Printf("Статус ответа: %d\n\n", r.status)
		}
	}
}
