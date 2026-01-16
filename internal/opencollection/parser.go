package opencollection

import (
	"fmt"

	"github.com/spf13/afero"
	"gopkg.in/yaml.v3"
)

// ParseCollectionFile reads and parses an opencollection.yml or opencollection.yaml file
func ParseCollectionFile(fs afero.Fs, filePath string) (*Collection, error) {
	// Read the file
	data, err := afero.ReadFile(fs, filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read opencollection file: %w", err)
	}

	// Parse YAML
	var collection Collection
	if err := yaml.Unmarshal(data, &collection); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	// Validate required fields
	if collection.Info.Name == "" {
		return nil, fmt.Errorf("required field 'info.name' is missing")
	}
	if collection.OpenCollection == "" {
		return nil, fmt.Errorf("required field 'opencollection' is missing")
	}

	return &collection, nil
}
