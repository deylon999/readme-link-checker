package probe

import (
	"net/http"
	"time"
)

var client = &http.Client{Timeout: 5 * time.Second}

func Check(address string) (int, string, error) {
	resp, err := client.Get(address)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()

	return resp.StatusCode, resp.Request.URL.String(), nil
}
