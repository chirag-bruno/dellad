package brucollection

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/afero"
)

// ParseBrunoJson reads and parses a bruno.json file
func ParseBrunoJson(fs afero.Fs, filePath string) (*BrunoJson, error) {
	// Read the file
	data, err := afero.ReadFile(fs, filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read bruno.json file: %w", err)
	}

	// Parse JSON
	var brunoJson BrunoJson
	if err := json.Unmarshal(data, &brunoJson); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	// Validate required fields
	if brunoJson.Name == "" {
		return nil, fmt.Errorf("required field 'name' is missing in bruno.json")
	}

	return &brunoJson, nil
}
