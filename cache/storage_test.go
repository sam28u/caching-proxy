package cache

import (
	"bytes"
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

// Test 2: Verify SSD/RAM Write and Read operations
func TestWriteAndRead(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "test-cache.json")

	// Create dummy data to save
	originalPayload := &Payload{
		Status:  200,
		Headers: map[string]string{"Content-Type": "application/json"},
		Body:    []byte(`{"message": "Hello World"}`),
		// NEW: Set the expiration 1 hour into the future so the Read function accepts it
		ExpiresAt: time.Now().Add(1 * time.Hour),
	}

	// Test the Write operation
	err := Write(filePath, originalPayload)
	if err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	// Test the Read operation
	loadedPayload, err := Read(filePath)
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}

	// Verify the data wasn't corrupted
	if loadedPayload.Status != originalPayload.Status {
		t.Errorf("Expected status %d, got %d", originalPayload.Status, loadedPayload.Status)
	}

	// Verify the binary body data matches exactly
	if !bytes.Equal(loadedPayload.Body, originalPayload.Body) {
		t.Errorf("Expected body %s, got %s", originalPayload.Body, loadedPayload.Body)
	}
}

// NEW TEST: Verify the TTL Expiration logic works
func TestExpiredRead(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "expired-cache.json")

	// Create a payload that expired 1 hour AGO
	expiredPayload := &Payload{
		Status:    200,
		Headers:   map[string]string{"Content-Type": "application/json"},
		Body:      []byte(`{"message": "I am too old!"}`),
		ExpiresAt: time.Now().Add(-1 * time.Hour),
	}

	// Write the intentionally expired file to disk
	err := Write(filePath, expiredPayload)
	if err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	// Attempt to read it
	_, err = Read(filePath)

	// We EXPECT an error here, specifically our custom ErrExpired
	if err != ErrExpired {
		t.Errorf("Expected ErrExpired, got %v", err)
	}
}