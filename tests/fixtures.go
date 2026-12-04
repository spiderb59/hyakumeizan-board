package tests

import (
	"os"
	"path/filepath"
	"testing"
)

// Fixture reads a recorded golden test fixture from tests/fixtures/<name>.
func Fixture(t *testing.T, name string) []byte {
	t.Helper()

	path := filepath.Join("..", "fixtures", name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}
	return data
}
