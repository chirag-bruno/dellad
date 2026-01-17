package brucollection

// BrunoJson represents the bruno.json file structure
type BrunoJson struct {
	Version string `json:"version"`
	Name    string `json:"name"`
	Type    string `json:"type"`
}

// DellaMetadata represents the metadata stored in .della/della.yml
type DellaMetadata struct {
	ID      string `yaml:"id"`      // Stable ID of the collection
	Name    string `yaml:"name"`    // Collection name from bruno.json
	Version string `yaml:"version"` // Collection version from bruno.json
}
