package opencollection

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/afero"
	"gopkg.in/yaml.v3"
)

const dellaYAMLFile = "della.yml"

// ReadDellaMetadata reads and parses .della/della.yml file
func ReadDellaMetadata(fs afero.Fs, collectionPath string) (*DellaMetadata, error) {
	dellaYAMLPath := filepath.Join(collectionPath, ".della", dellaYAMLFile)

	// Check if file exists
	exists, err := afero.Exists(fs, dellaYAMLPath)
	if err != nil {
		return nil, fmt.Errorf("failed to check for della.yml: %w", err)
	}
	if !exists {
		return nil, nil // File doesn't exist, return nil
	}

	// Read the file
	data, err := afero.ReadFile(fs, dellaYAMLPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read della.yml: %w", err)
	}

	// Parse YAML
	var metadata DellaMetadata
	if err := yaml.Unmarshal(data, &metadata); err != nil {
		return nil, fmt.Errorf("failed to parse della.yml: %w", err)
	}

	return &metadata, nil
}

// WriteDellaMetadata writes metadata to .della/della.yml file
func WriteDellaMetadata(fs afero.Fs, collectionPath string, metadata *DellaMetadata) error {
	dellaDir := filepath.Join(collectionPath, ".della")
	dellaYAMLPath := filepath.Join(dellaDir, dellaYAMLFile)

	// Ensure .della directory exists
	if err := fs.MkdirAll(dellaDir, 0755); err != nil {
		return fmt.Errorf("failed to create .della directory: %w", err)
	}

	// Marshal to YAML
	data, err := yaml.Marshal(metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal della metadata: %w", err)
	}

	// Write to file
	if err := afero.WriteFile(fs, dellaYAMLPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write della.yml: %w", err)
	}

	return nil
}

// DellaExists checks if .della directory exists
func DellaExists(fs afero.Fs, collectionPath string) (bool, error) {
	dellaDir := filepath.Join(collectionPath, ".della")
	exists, err := afero.Exists(fs, dellaDir)
	if err != nil {
		return false, fmt.Errorf("failed to check for .della directory: %w", err)
	}
	if !exists {
		return false, nil
	}

	// Verify it's a directory
	info, err := fs.Stat(dellaDir)
	if err != nil {
		return false, fmt.Errorf("failed to stat .della directory: %w", err)
	}
	return info.IsDir(), nil
}
