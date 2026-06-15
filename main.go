package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/sam28u/caching-proxy/cache"
	"github.com/sam28u/caching-proxy/proxy"
)

func main() {
	port := flag.Int("port", 3000, "Port to run the caching proxy on")
	origin := flag.String("origin", "", "Origin URL to forward requests to")
	clearCache := flag.Bool("clear-cache", false, "Clear all cached responses")
	ttl := flag.Duration("ttl", 24*time.Hour, "Time-to-live for cache (e.g., 1h, 30m, 60s)")
	flag.Parse()

	homeDir, _ := os.UserHomeDir()
	ramDir := "/tmp/caching-proxy"
	ssdDir := filepath.Join(homeDir, ".cache", "caching-proxy")

	if *clearCache {
		cache.ClearAll(ramDir, ssdDir)
		fmt.Println("Cache cleared successfully from RAM and SSD.")
		return
	}

	if *origin == "" {
		log.Fatal("Error: --origin is required. Usage: caching-proxy --port <number> --origin <url>")
	}

	cache.EnsureDir(ramDir)
	cache.EnsureDir(ssdDir)

	http.HandleFunc("/", proxy.NewHandler(*origin, ramDir, ssdDir, *ttl))

	fmt.Printf("Caching proxy started on port %d\n", *port)
	fmt.Printf("Forwarding requests to %s\n", *origin)
	fmt.Printf("L1 Cache (RAM): %s\n", ramDir)
	fmt.Printf("L2 Cache (SSD): %s\n", ssdDir)
	fmt.Printf("Cache TTL: %v\n", *ttl)

	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", *port), nil))
}