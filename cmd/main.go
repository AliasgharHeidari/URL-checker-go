package main

import (
	"bufio"
	"cmd/main.go/services"
	"fmt"
	"os"
	"sync"

	"github.com/sirupsen/logrus"
)

func main() {
	// Configure logger
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
	logrus.SetLevel(logrus.InfoLevel)

	// Open URLs file
	file, err := os.Open("urls/urls.txt")
	if err != nil {
		logrus.WithError(err).Fatal("Error opening URLs file")
	}
	defer file.Close()

	// Read URLs
	scanner := bufio.NewScanner(file)
	var urls []string

	for scanner.Scan() {
		url := scanner.Text()

		if url == "" {
			continue
		}

		urls = append(urls, url)
	}

	if err := scanner.Err(); err != nil {
		logrus.WithError(err).Fatal("Error reading URLs file")
	}

	logrus.WithField("total", len(urls)).Info("URLs loaded")

	// Create WaitGroup and Channel
	var wg sync.WaitGroup

	results := make(chan services.Result, len(urls))

	// Start Goroutines
	for _, targetURL := range urls {
		wg.Add(1)

		go func(targetURL string) {
			defer wg.Done()

			result := services.GetUrl(targetURL)
			results <- result

		}(targetURL)
	}

	// Wait for all Goroutines and close Channel
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect and log results
	counter := 0

	for result := range results {
		counter++

		fields := logrus.Fields{
			"url":      result.URL,
			"duration": result.Duration.Milliseconds(),
		}

		if result.Err != nil {
			fields["error"] = result.Err

			if result.InvalidURL {
				logrus.WithFields(fields).Warn("Invalid URL")
				fmt.Println("================================")
			} else {
				logrus.WithFields(fields).Error("Request failed")
				fmt.Println("================================")
			}

			continue
		}

		fields["status"] = result.StatusCode

		if result.StatusCode >= 400 {
			logrus.WithFields(fields).Warn("HTTP error status")
			fmt.Println("================================")
		} else {
			logrus.WithFields(fields).Info("URL checked successfully")
			fmt.Println("================================")
		}
	}

	logrus.WithFields(logrus.Fields{
		"total":     len(urls),
		"completed": counter,
	}).Info("All URL checks finished")
}
