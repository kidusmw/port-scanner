package main

import (
	"fmt"
	"net"
	"sort"
	"sync"
	"time"
)

func scanPort(host string, port int) bool {
	address := net.JoinHostPort(host, fmt.Sprintf("%d", port))
	conn, err := net.DialTimeout("tcp", address, 1*time.Second)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func main() {
	host := "scanme.nmap.org"

	fmt.Printf("Scanning %s....\n", host)

	start := time.Now()
	var wg sync.WaitGroup
	openPorts := make(chan int, 1024)

	for port := 1; port <= 1024; port++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			if scanPort(host, p) {
				openPorts <- p
			}
		}(port)
	}
	wg.Wait()
	close(openPorts)
	var results []int
	for port := range openPorts {
		results = append(results, port)
	}
	sort.Ints(results)
	for _, port := range results {
		fmt.Printf("Port %d is OPEN\n", port)
	}
	fmt.Printf("Scan complete in: %s\n", time.Since(start))
}
