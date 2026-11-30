package probe

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

var client = &http.Client{Timeout: 5 * time.Second}

func Check(address string) {
	resp, err := client.Get(address)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Не получилось обратиться по адресу %s: %v\n", address, err)
		return
	}
	defer resp.Body.Close()

	code := resp.StatusCode
	switch {
	case code >= 200 && code <= 299:
		fmt.Println("открывается")
	case code == 404:
		fmt.Println("страница не найдена")
	default:
		fmt.Printf("Статус ответа: %d\n\n", code)
	}
}
