package probe

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

var client = &http.Client{Timeout: 5 * time.Second}

func Check(address string) (int, error) {
	resp, err := client.Get(address)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Не получилось обратиться по адресу %s: %v\n", address, err)
		return 0, err
	}
	defer resp.Body.Close()

	code := resp.StatusCode
	switch {
	case code >= 200 && code <= 299:
		fmt.Println("открывается")
	case code == 404:
		fmt.Println("страница не найдена")
	case code == 401 || code == 403:
		fmt.Println("доступ ограничен")
	case code == 429:
		fmt.Println("слишком много запросов")
	case code >= 500 && code <= 599:
		fmt.Println("ошибка сайта")
	default:
		fmt.Printf("Статус ответа: %d\n\n", code)
	}

	return code, nil
}
