package cache
import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)
func TestGenerateKey(t *testing.T) {
	url := "http://dummyjson.com/products"
	key1 := GenerateKey(url)
	key2 := GenerateKey(url)
	if key1 != key2 {
		t.Errorf("Expected identical keys, got %s and %s", key1, key2)
	}
}
func TestWriteAndRead(t *testing.T) {
	ramDir := t.TempDir()
	ssdDir := t.TempDir()
	filePath := filepath.Join(ssdDir, "test-cache.json")
	originalPayload := &Payload{
		Status:    200,
		Headers:   map[string]string{"Content-Type": "application/json"},
		Body:      []byte(`{"message": "Hello World"}`),
		ExpiresAt: time.Now().Add(1 * time.Hour),
	}
	err := Write(filePath, originalPayload)
	if err != nil {
		t.Fatalf("Write failed: %v", err)
	}
	loadedPayload, err := Read(filePath, ramDir, ssdDir)
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}
	if loadedPayload.Status != originalPayload.Status {
		t.Errorf("Expected status %d, got %d", originalPayload.Status, loadedPayload.Status)
	}
	if !bytes.Equal(loadedPayload.Body, originalPayload.Body) {
		t.Errorf("Expected body %s, got %s", originalPayload.Body, loadedPayload.Body)
	}
}
func TestExpiredReadCleansBothTiers(t *testing.T) {
	ramDir := t.TempDir()
	ssdDir := t.TempDir()
	key := GenerateKey("http://test.com")
	ramFile := filepath.Join(ramDir, key)
	ssdFile := filepath.Join(ssdDir, key)
	expiredPayload := &Payload{
		Status:    200,
		ExpiresAt: time.Now().Add(-1 * time.Hour),
	}
	Write(ramFile, expiredPayload)
	Write(ssdFile, expiredPayload)
	_, err := Read(ssdFile, ramDir, ssdDir)
	if err != ErrExpired {
		t.Fatalf("Expected ErrExpired, got %v", err)
	}
	if _, err := os.Stat(ssdFile); !os.IsNotExist(err) {
		t.Error("Expired file still exists in SSD")
	}
	if _, err := os.Stat(ramFile); !os.IsNotExist(err) {
		t.Error("Expired file still exists in RAM")
	}
}