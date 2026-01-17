package brucollection

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/afero"
)

// NormalizePath resolves the path to an absolute, cleaned path
func NormalizePath(path string) (string, error) {
	// If already absolute, clean it
	if filepath.IsAbs(path) {
		return filepath.Clean(path), nil
	}

	// Resolve relative path
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("failed to resolve absolute path: %w", err)
	}

	return filepath.Clean(absPath), nil
}

// GenerateStableID creates a stable ID from a path using SHA256 hash
func GenerateStableID(path string) string {
	hash := sha256.Sum256([]byte(path))
	return hex.EncodeToString(hash[:])
}

// FindBrunoJsonFile checks for bruno.json in the directory
func FindBrunoJsonFile(fs afero.Fs, dir string) (string, error) {
	brunoPath := filepath.Join(dir, "bruno.json")
	exists, err := afero.Exists(fs, brunoPath)
	if err != nil {
		return "", fmt.Errorf("failed to check for bruno.json: %w", err)
	}
	if !exists {
		return "", fmt.Errorf("no bruno.json found in directory: %s", dir)
	}

	// Verify it's a file, not a directory
	info, err := fs.Stat(brunoPath)
	if err != nil {
		return "", fmt.Errorf("failed to stat bruno.json: %w", err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("bruno.json is a directory, not a file: %s", brunoPath)
	}

	return brunoPath, nil
}

// ValidateDirectory checks if the path exists and is a directory
func ValidateDirectory(fs afero.Fs, path string) error {
	info, err := fs.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("path does not exist: %s", path)
		}
		return fmt.Errorf("failed to stat path: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("path is not a directory: %s", path)
	}
	return nil
}
