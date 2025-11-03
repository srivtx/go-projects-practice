package main

import (
	"fmt"
	"net/http"
	"time"
)

func checkWebsite(url string, ch chan string) {
	_, err := http.Get(url)
	if err != nil {
		ch <- fmt.Sprintf("❌ %s is DOWN (%v)", url, err)
		return
	}
	ch <- fmt.Sprintf("✅ %s is UP", url)
}

func main3() {
	websites := []string{
		"https://google.com",
		"https://github.com",
		"https://golang.org",
		"https://srivatx.dev", // example custom domain
	}

	ch := make(chan string) // create a channel for results

	start := time.Now()

	for _, site := range websites {
		// launch each check concurrently
		go checkWebsite(site, ch)
	}

	// Collect results for each website
	for range websites {
		fmt.Println(<-ch)
	}

	elapsed := time.Since(start)
	fmt.Printf("\n⏱️ Checked %d sites in %v\n", len(websites), elapsed)
}
