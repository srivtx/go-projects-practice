package main

import (
	"flag"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

// scanResult holds the result for a single port
type scanResult struct {
	Port int
	Open bool
	Err  error
}

/* -----------------------
   Core utilities
   ----------------------- */

// parseFlags reads CLI flags and returns values.
// All flags are parsed here so main remains tiny.
func parseFlags() (host string, portSpec string, timeout time.Duration, concurrency int) {
	hostFlag := flag.String("host", "localhost", "Host to scan (hostname or IP)")
	portSpecFlag := flag.String("ports", "1-1024", "Ports to scan (range like 1-1024 or list like 22,80,443)")
	timeoutMS := flag.Int("timeout", 300, "Dial timeout in milliseconds")
	concurrencyFlag := flag.Int("c", 100, "Max concurrent workers")
	flag.Parse()

	host = *hostFlag
	portSpec = *portSpecFlag
	timeout = time.Duration(*timeoutMS) * time.Millisecond
	concurrency = *concurrencyFlag
	return
}

// parsePorts takes strings like "1-1024" or "22,80,443" and returns []int ports
func parsePorts(input string) ([]int, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, fmt.Errorf("empty port specification")
	}

	var ports []int
	parts := strings.Split(input, ",")
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if strings.Contains(p, "-") {
			bounds := strings.SplitN(p, "-", 2)
			if len(bounds) != 2 {
				return nil, fmt.Errorf("invalid range: %s", p)
			}
			start, err1 := strconv.Atoi(strings.TrimSpace(bounds[0]))
			end, err2 := strconv.Atoi(strings.TrimSpace(bounds[1]))
			if err1 != nil || err2 != nil {
				return nil, fmt.Errorf("invalid range numbers: %s", p)
			}
			if start < 1 {
				start = 1
			}
			if end > 65535 {
				end = 65535
			}
			if start > end {
				return nil, fmt.Errorf("range start > end: %s", p)
			}
			for i := start; i <= end; i++ {
				ports = append(ports, i)
			}
		} else {
			n, err := strconv.Atoi(p)
			if err != nil {
				return nil, fmt.Errorf("invalid port: %s", p)
			}
			if n < 1 || n > 65535 {
				return nil, fmt.Errorf("port out of range: %d", n)
			}
			ports = append(ports, n)
		}
	}
	return ports, nil
}

// scanPort attempts a TCP connection to host:port with the provided timeout.
// It returns a scanResult indicating open/closed and any error.
func scanPort(host string, port int, timeout time.Duration) scanResult {
	address := net.JoinHostPort(host, strconv.Itoa(port)) // safe for IPv6 too
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return scanResult{Port: port, Open: false, Err: err}
	}
	_ = conn.Close()
	return scanResult{Port: port, Open: true, Err: nil}
}

/* -----------------------
   Orchestration / runner
   ----------------------- */

// runScan runs concurrent scans for the provided ports and returns all results.
// This function encapsulates the concurrency logic (semaphore, goroutines, waitgroup).
func runScan(host string, ports []int, timeout time.Duration, concurrency int) []scanResult {
	sem := make(chan struct{}, concurrency)
	resultsCh := make(chan scanResult, len(ports))
	var wg sync.WaitGroup

	for _, port := range ports {
		wg.Add(1)
		sem <- struct{}{} // acquire a slot
		go func(p int) {
			defer wg.Done()
			defer func() { <-sem }() // release slot
			res := scanPort(host, p, timeout)
			resultsCh <- res
		}(port)
	}

	// close resultsCh once all workers are done
	go func() {
		wg.Wait()
		close(resultsCh)
	}()

	// collect results into a slice
	var results []scanResult
	for r := range resultsCh {
		results = append(results, r)
	}
	return results
}

// printResults prints only open ports and summary.
// We separated printing so the runner can be tested or reused without printing.
func printResults(results []scanResult) {
	var openPorts []int
	for _, r := range results {
		if r.Open {
			fmt.Printf("Open:  %5d/tcp\n", r.Port)
			openPorts = append(openPorts, r.Port)
		}
	}
	if len(openPorts) == 0 {
		fmt.Println("No open TCP ports found in the given range (or they are filtered).")
	} else {
		fmt.Printf("Open ports: %v\n", openPorts)
	}
}

/* -----------------------
   main (tiny, orchestrates)
   ----------------------- */

func main4() {
	// read CLI flags
	host, portSpec, timeout, concurrency := parseFlags()

	// parse port specification
	ports, err := parsePorts(portSpec)
	if err != nil {
		fmt.Println("Invalid port specification:", err)
		return
	}

	fmt.Printf("Scanning %s ports: %s (timeout=%s concurrency=%d)\n", host, portSpec, timeout, concurrency)

	// run scan (concurrent)
	results := runScan(host, ports, timeout, concurrency)

	// print results
	printResults(results)
}
