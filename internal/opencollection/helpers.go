package opencollection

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

// FindOpenCollectionFile checks for opencollection.yml or opencollection.yaml in the directory
func FindOpenCollectionFile(fs afero.Fs, dir string) (string, error) {
	// Try opencollection.yml first
	ymlPath := filepath.Join(dir, "opencollection.yml")
	exists, err := afero.Exists(fs, ymlPath)
	if err != nil {
		return "", fmt.Errorf("failed to check for opencollection.yml: %w", err)
	}
	if exists {
		// Verify it's a file, not a directory
		info, err := fs.Stat(ymlPath)
		if err != nil {
			return "", fmt.Errorf("failed to stat opencollection.yml: %w", err)
		}
		if !info.IsDir() {
			return ymlPath, nil
		}
	}

	// Try opencollection.yaml
	yamlPath := filepath.Join(dir, "opencollection.yaml")
	exists, err = afero.Exists(fs, yamlPath)
	if err != nil {
		return "", fmt.Errorf("failed to check for opencollection.yaml: %w", err)
	}
	if exists {
		// Verify it's a file, not a directory
		info, err := fs.Stat(yamlPath)
		if err != nil {
			return "", fmt.Errorf("failed to stat opencollection.yaml: %w", err)
		}
		if !info.IsDir() {
			return yamlPath, nil
		}
	}

	return "", fmt.Errorf("no opencollection.yml or opencollection.yaml found in directory: %s", dir)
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
