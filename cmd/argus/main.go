package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

func main() {
	services := os.Args[1:]

	var wg sync.WaitGroup

	for _, service := range services {

		wg.Go(func() {
			result, err := checkHTTP(service)

			if err != nil {
				log.Printf("Check failed after %s: %v", result.ResponseTime, err)
			} else {
				log.Printf("%s | %d | up=%t | %s",
					result.URL,
					result.StatusCode,
					result.IsUp,
					result.ResponseTime,
				)
			}
		})
	}

	wg.Wait()

	http.HandleFunc("GET /health", health)

	log.Println("Starting Argus at http://127.0.0.1:8080/health")
	if err := http.ListenAndServe("127.0.0.1:8080", nil); err != nil {
		log.Fatal(err)
	}
}

func checkHTTP(url string) (CheckResult, error) {

	client := http.Client{Timeout: 5 * time.Second}

	start := time.Now()
	resp, err := client.Get(url)
	elapsed := time.Since(start)

	result := CheckResult{
		URL:          url,
		ResponseTime: elapsed,
		CheckedAt:    start,
	}

	if err != nil {
		return result, err
	}
	defer resp.Body.Close()

	// For now, only a final 2xx response counts as up.
	result.StatusCode = resp.StatusCode
	result.IsUp = resp.StatusCode >= 200 && resp.StatusCode < 300

	return result, nil
}

func health(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "OK")
}

type CheckResult struct {
	URL          string
	StatusCode   int
	ResponseTime time.Duration
	CheckedAt    time.Time
	IsUp         bool
}
