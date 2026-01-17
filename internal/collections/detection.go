package collections

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/afero"
)

// DetectCollectionType inspects a directory and determines if it's an
// OpenCollection (opencollection.yml) or BruCollection (bruno.json)
func DetectCollectionType(fs afero.Fs, dir string) (CollectionType, error) {
	// Check for OpenCollection first (opencollection.yml or opencollection.yaml)
	openYmlPath := filepath.Join(dir, "opencollection.yml")
	openYamlPath := filepath.Join(dir, "opencollection.yaml")

	if exists, _ := afero.Exists(fs, openYmlPath); exists {
		info, err := fs.Stat(openYmlPath)
		if err == nil && !info.IsDir() {
			return CollectionTypeOpen, nil
		}
	}

	if exists, _ := afero.Exists(fs, openYamlPath); exists {
		info, err := fs.Stat(openYamlPath)
		if err == nil && !info.IsDir() {
			return CollectionTypeOpen, nil
		}
	}

	// Check for Bruno collection (bruno.json)
	brunoJsonPath := filepath.Join(dir, "bruno.json")
	if exists, _ := afero.Exists(fs, brunoJsonPath); exists {
		info, err := fs.Stat(brunoJsonPath)
		if err == nil && !info.IsDir() {
			return CollectionTypeBru, nil
		}
	}

	return "", fmt.Errorf("no recognizable collection file found in directory: %s (expected opencollection.yml or bruno.json)", dir)
}
