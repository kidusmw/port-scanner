package main

import (
	"fmt"
	"net"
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

	for port := 1; port <= 1024; port++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			if scanPort(host, port) {
				fmt.Printf("Port %d is OPEN\n", port)
			}
		}(port)
	}
	wg.Wait()
	fmt.Printf("Scan complete in: %s\n", time.Since(start))
}
