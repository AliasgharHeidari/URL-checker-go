package services

import (
	"fmt"
	"net/http"
	"net/url"
	"time"
)

var client = &http.Client{
	Timeout: 10 * time.Second,
}

type Result struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	Err        error
	InvalidURL bool
}

func GetUrl(url string) Result {
	start := time.Now()

	err := ValidateUrl(url)
	if err != nil {
		return Result{
			URL:        url,
			Duration:   time.Since(start),
			Err:        err,
			InvalidURL: true,
		}
	}

	resp, err := client.Get(url)
	if err != nil {
		fmt.Println("Request failed:", err)
		return Result{}
	}
	defer resp.Body.Close()

	return Result{
		URL:        url,
		StatusCode: resp.StatusCode,
		Duration:   time.Since(start),
		Err:        nil,
		InvalidURL: false,
	}

}

func ValidateUrl(rawURl string) error {

	parsedUrl, err := url.ParseRequestURI(rawURl)
	if err != nil {
		return fmt.Errorf("invalid url: %w", err)
	}

	if parsedUrl.Scheme != "http" && parsedUrl.Scheme != "https" {
		return fmt.Errorf("invalid URL scheme: %s", parsedUrl.Scheme)
	}

	if parsedUrl.Hostname() == "" {
		return fmt.Errorf("URL hostname is missing")
	}

	return nil

}
