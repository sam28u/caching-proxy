package proxy

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time" // NEW: Required to pass a TTL to the handler
)

func TestProxyHandler(t *testing.T) {
	// 1. Create a fake Origin Server that returns dummy data
	mockOrigin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "Hello from the fake origin!"}`))
	}))
	// Defer ensures the fake server shuts down the millisecond the test finishes
	defer mockOrigin.Close()

	// 2. Set up temporary cache directories that auto-delete after the test
	ramDir := t.TempDir()
	ssdDir := t.TempDir()

	// 3. Initialize your proxy handler, pointing it at the fake origin
	// NEW: We added a 5-minute TTL to satisfy the new NewHandler signature
	handler := NewHandler(mockOrigin.URL, ramDir, ssdDir, 5*time.Minute)

	// --- TEST 1: The Cache MISS ---
	// Create a fake incoming request from a "user"
	req1 := httptest.NewRequest(http.MethodGet, "/api/data", nil)
	// Create a recorder to capture what your proxy sends back
	rec1 := httptest.NewRecorder()

	// Fire the request at the proxy
	handler.ServeHTTP(rec1, req1)

	// Check if the proxy correctly identified it as a MISS
	if status := rec1.Header().Get("X-Cache"); status != "MISS" {
		t.Errorf("First request: expected X-Cache: MISS, got %s", status)
	}

	// --- TEST 2: The Cache HIT ---
	// Fire the exact same request a second time
	req2 := httptest.NewRequest(http.MethodGet, "/api/data", nil)
	rec2 := httptest.NewRecorder()

	handler.ServeHTTP(rec2, req2)

	// Check if the proxy correctly served it from RAM
	if status := rec2.Header().Get("X-Cache"); status != "HIT-L1 (RAM)" {
		t.Errorf("Second request: expected X-Cache: HIT-L1 (RAM), got %s", status)
	}

	// Check if the data matches what the fake origin originally sent
	if body := rec2.Body.String(); body != `{"message": "Hello from the fake origin!"}` {
		t.Errorf("Expected body to match origin, got %s", body)
	}
}