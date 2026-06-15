package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

var ErrExpired = errors.New("cache expired")

type Payload struct {
	Status    int               `json:"status"`
	Headers   map[string]string `json:"headers"`
	Body      []byte            `json:"body"`
	ExpiresAt time.Time         `json:"expires_at"`
}

func GenerateKey(url string) string {
	hash := sha256.Sum256([]byte(url))
	return hex.EncodeToString(hash[:]) + ".json"
}

func EnsureDir(path string) error {
	return os.MkdirAll(path, 0755)
}

func Read(filePath string, ramDir string, ssdDir string) (*Payload, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var payload Payload
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}

	if time.Now().After(payload.ExpiresAt) {
		key := filepath.Base(filePath)
		os.Remove(filepath.Join(ramDir, key))
		os.Remove(filepath.Join(ssdDir, key))
		return nil, ErrExpired
	}

	return &payload, nil
}

func Write(filePath string, payload *Payload) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return os.WriteFile(filePath, data, 0644)
}

func ClearAll(ramDir, ssdDir string) {
	os.RemoveAll(ramDir)
	os.RemoveAll(ssdDir)
}