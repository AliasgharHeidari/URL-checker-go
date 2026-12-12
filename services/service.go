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

func GetUrl(url string) {
	err := ValidateUrl(url)
	start := time.Now()

	resp, err := client.Get(url)
	if err != nil {
		fmt.Println("Request failed:", err)
		return
	}
	defer resp.Body.Close()

	ping := time.Since(start)

	fmt.Println("URL:", url)
	fmt.Println("Status:", resp.StatusCode)
	fmt.Println("ping:", ping.Milliseconds(), "ms")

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
