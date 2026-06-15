package proxy

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"time"
	"github.com/sam28u/caching-proxy/cache"
)

func NewHandler(origin string, ramPath string, ssdPath string, ttl time.Duration) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete && r.URL.Path == "/admin/clear-cache" {
			cache.ClearAll(ramPath, ssdPath)
			cache.EnsureDir(ramPath)
			cache.EnsureDir(ssdPath)
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("Cache cleared remotely via API.\n"))
			log.Println("[ADMIN] Cache cleared remotely.")
			return
		}

		targetUrl := origin + r.URL.Path

		if r.Method == http.MethodGet {
			cacheKey := cache.GenerateKey(targetUrl)
			ramFile := filepath.Join(ramPath, cacheKey)
			ssdFile := filepath.Join(ssdPath, cacheKey)

			if payload, err := cache.Read(ramFile, ramPath, ssdPath); err == nil {
				sendResponse(w, payload, "HIT-L1 (RAM)")
				log.Printf("[HIT-L1] %s\n", targetUrl)
				return
			}

			if payload, err := cache.Read(ssdFile, ramPath, ssdPath); err == nil {
				sendResponse(w, payload, "HIT-L2 (SSD)")
				log.Printf("[HIT-L2] %s\n", targetUrl)
				cache.Write(ramFile, payload)
				return
			}

			log.Printf("[MISS] Fetching %s\n", targetUrl)
			payload, err := fetchFromOrigin(r, targetUrl)
			if err != nil {
				http.Error(w, "Bad Gateway", http.StatusBadGateway)
				return
			}
			payload.ExpiresAt = time.Now().Add(ttl)
			cache.Write(ssdFile, payload)
			cache.Write(ramFile, payload)
			sendResponse(w, payload, "MISS")
			return
		}

		log.Printf("[%s] Pass-through: %s\n", r.Method, targetUrl)
		payload, err := fetchFromOrigin(r, targetUrl)
		if err != nil {
			http.Error(w, "Bad Gateway", http.StatusBadGateway)
			return
		}
		sendResponse(w, payload, "PASSTHROUGH")
	}
}

func fetchFromOrigin(r *http.Request, targetUrl string) (*cache.Payload, error) {
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(r.Method, targetUrl, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, err
	}
	for key, values := range r.Header {
		for _, v := range values {
			req.Header.Add(key, v)
		}
	}
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	headers := make(map[string]string)
	for key, values := range resp.Header {
		if len(values) > 0 {
			headers[key] = values[0]
		}
	}
	return &cache.Payload{
		Status:  resp.StatusCode,
		Headers: headers,
		Body:    respBodyBytes,
	}, nil
}

func sendResponse(w http.ResponseWriter, payload *cache.Payload, cacheStatus string) {
	for k, v := range payload.Headers {
		w.Header().Set(k, v)
	}
	w.Header().Set("X-Cache", cacheStatus)
	w.WriteHeader(payload.Status)
	w.Write(payload.Body)
}