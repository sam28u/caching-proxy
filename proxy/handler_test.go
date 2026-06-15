package proxy
import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)
func TestProxyHandler(t *testing.T) {
	mockOrigin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "Hello from the fake origin!"}`))
	}))
	defer mockOrigin.Close()
	ramDir := t.TempDir()
	ssdDir := t.TempDir()
	handler := NewHandler(mockOrigin.URL, ramDir, ssdDir, 5*time.Minute)
	req1 := httptest.NewRequest(http.MethodGet, "/api/data", nil)
	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, req1)
	if status := rec1.Header().Get("X-Cache"); status != "MISS" {
		t.Errorf("First request: expected X-Cache: MISS, got %s", status)
	}
	req2 := httptest.NewRequest(http.MethodGet, "/api/data", nil)
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)
	if status := rec2.Header().Get("X-Cache"); status != "HIT-L1 (RAM)" {
		t.Errorf("Second request: expected X-Cache: HIT-L1 (RAM), got %s", status)
	}
	if body := rec2.Body.String(); body != `{"message": "Hello from the fake origin!"}` {
		t.Errorf("Expected body to match origin, got %s", body)
	}
}