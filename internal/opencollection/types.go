package opencollection

// Collection represents an opencollection document structure
// This is a subset of the full schema focusing on essential metadata
type Collection struct {
	Info           Info   `yaml:"info"`
	OpenCollection string `yaml:"opencollection"`
	Bundled        bool   `yaml:"bundled"`
}

// Info contains metadata about the collection
type Info struct {
	Name    string   `yaml:"name"`
	Version string   `yaml:"version"`
	Summary string   `yaml:"summary"`
	Authors []Author `yaml:"authors"`
}

// Author represents an author of the collection
type Author struct {
	Name  string `yaml:"name"`
	Email string `yaml:"email"`
	URL   string `yaml:"url"`
}

// DellaMetadata represents the metadata stored in .della/della.yml
type DellaMetadata struct {
	ID      string `yaml:"id"`      // Stable ID of the collection
	Name    string `yaml:"name"`    // Collection name from info.name
	Version string `yaml:"version"` // Collection version from info.version
	Summary string `yaml:"summary"` // Collection summary from info.summary
}
