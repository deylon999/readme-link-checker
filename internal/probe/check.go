package probe

import (
	"net/http"
	"time"
)

type Checker struct {
	client *http.Client
}

func New(timeout time.Duration) *Checker {
	return &Checker{client: &http.Client{Timeout: timeout}}
}

func (c *Checker) Check(address string) (int, string, error) {
	resp, err := c.client.Get(address)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()

	return resp.StatusCode, resp.Request.URL.String(), nil
}
