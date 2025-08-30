package parser

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type Config struct {
	TimeoutSec  int
	MaxRetries  int
	RateLimiter <-chan time.Time
}

func GetData(ctx context.Context, url, selector string, cfg Config) (string, error) {
	var lastErr error
	cl := &http.Client{Timeout: time.Duration(cfg.TimeoutSec) * time.Second}

	for attempt := 1; attempt <= cfg.MaxRetries; attempt++ {
		<-cfg.RateLimiter

		r, err := http.NewRequestWithContext(ctx, "GET", url, nil)

		if err != nil {
			return "", err
		}

		rsp, err := cl.Do(r)

		if err != nil {
			lastErr = err

		} else if rsp.StatusCode >= 400 {
			lastErr = fmt.Errorf("bad status: %s", rsp.Status)

		} else {
			defer rsp.Body.Close()
			d, err := goquery.NewDocumentFromReader(rsp.Body)

			if err != nil {
				return "", err
			}

			sl := d.Find(selector)

			if sl.Length() == 0 {
				return "", fmt.Errorf("selector not found")
			}

			return sl.First().Text(), nil
		}

		time.Sleep(time.Duration(attempt*2) * time.Second)
	}

	return "", lastErr
}
