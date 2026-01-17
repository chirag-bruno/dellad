package brucollection

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	bruno "github.com/chirag-bruno/bruno-lang"
	"github.com/chirag-bruno/dellad/internal/collections"
	"github.com/spf13/afero"
)

// GetFileCategory determines the category of a .bru file
// Returns the category and whether the file is a valid .bru file
func GetFileCategory(filePath string) (collections.FileCategory, bool) {
	// Must be .bru
	ext := filepath.Ext(filePath)
	if ext != ".bru" {
		return "", false
	}

	base := filepath.Base(filePath)

	// Check for collection.bru
	if base == "collection.bru" {
		return collections.FileCategoryCollection, true
	}

	// Check for folder.bru
	if base == "folder.bru" {
		return collections.FileCategoryFolder, true
	}

	// Check if file is in environments/ directory
	normalized := filepath.ToSlash(filePath)
	if strings.Contains(normalized, "/environments/") {
		return collections.FileCategoryEnvironment, true
	}

	// Otherwise it's a request file
	return collections.FileCategoryRequest, true
}

// IsRequestFile determines if a file path is a Bruno request file (.bru)
// Excludes:
// - Files in environments/ directory
// - collection.bru files
// - folder.bru files
// - Only includes .bru files
func IsRequestFile(filePath string) bool {
	category, valid := GetFileCategory(filePath)
	return valid && category == collections.FileCategoryRequest
}

// IsParsableFile determines if a file should be parsed (any .bru file)
func IsParsableFile(filePath string) bool {
	_, valid := GetFileCategory(filePath)
	return valid
}

// ItemMetadata represents parsed metadata from a .bru file
type ItemMetadata struct {
	Path         string
	FileCategory collections.FileCategory
	Type         string // "http", "graphql", "grpc", "websocket" (for requests)
	Method       string // HTTP method (for requests)
	URL          string // URL (for requests)
	PathParams   []string
	Name         string // Name from meta block (for folders/environments)
	Seq          int    // Sequence number (for folders)
	MTime        time.Time
}

// ParseItemMetadata parses a .bru file and extracts metadata based on file category
func ParseItemMetadata(fs afero.Fs, filePath string) (*ItemMetadata, error) {
	// Determine file category
	category, valid := GetFileCategory(filePath)
	if !valid {
		return nil, fmt.Errorf("not a valid .bru file: %s", filePath)
	}

	// Read file
	data, err := afero.ReadFile(fs, filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Get file modification time
	fileInfo, err := fs.Stat(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat file: %w", err)
	}
	mtime := fileInfo.ModTime()

	// Initialize metadata
	metadata := &ItemMetadata{
		Path:         filePath,
		FileCategory: category,
		PathParams:   []string{},
		MTime:        mtime,
	}

	// Parse based on file category
	switch category {
	case collections.FileCategoryCollection:
		// collection.bru - parse as collection metadata using collectionBruToJson
		if err := parseCollectionBru(string(data), metadata); err != nil {
			return nil, fmt.Errorf("failed to parse collection.bru: %w", err)
		}

	case collections.FileCategoryFolder:
		// folder.bru - parse as folder metadata using collectionBruToJson
		if err := parseFolderBru(string(data), metadata); err != nil {
			return nil, fmt.Errorf("failed to parse folder.bru: %w", err)
		}

	case collections.FileCategoryEnvironment:
		// Environment .bru file
		if err := parseEnvironmentBru(string(data), metadata); err != nil {
			return nil, fmt.Errorf("failed to parse environment .bru file: %w", err)
		}

	case collections.FileCategoryRequest:
		// Request .bru file - use standard bruToJson
		bruDoc, err := bruno.BruToJSONDoc(string(data))
		if err != nil {
			return nil, fmt.Errorf("failed to parse .bru file: %w", err)
		}

		// Determine request type and extract URL/method from bru data
		if err := extractBruMetadata(bruDoc, metadata); err != nil {
			return nil, err
		}

		// Extract path params from URL
		extractPathParamsFromURL(metadata.URL, &metadata.PathParams)

		// Remove duplicates from path params
		metadata.PathParams = removeDuplicates(metadata.PathParams)
	}

	return metadata, nil
}

// parseCollectionBru parses collection.bru file content
func parseCollectionBru(data string, metadata *ItemMetadata) error {
	// collection.bru files use the collection format - parse using CollectionBruToJSON
	doc, err := bruno.CollectionBruToJSON(data)
	if err != nil {
		return fmt.Errorf("failed to parse bru file: %w", err)
	}

	// Extract name from meta if present
	if doc.Meta != nil && doc.Meta.Name != "" {
		metadata.Name = doc.Meta.Name
	}

	return nil
}

// parseFolderBru parses folder.bru file content
func parseFolderBru(data string, metadata *ItemMetadata) error {
	// folder.bru files use the collection format - parse using CollectionBruToJSON
	// They have a meta block with name and seq
	doc, err := bruno.CollectionBruToJSON(data)
	if err != nil {
		return fmt.Errorf("failed to parse bru file: %w", err)
	}

	// Extract name from meta
	if doc.Meta != nil {
		metadata.Name = doc.Meta.Name
	}

	// Note: Seq is not available in CollectionMeta, it's parsed separately
	// The seq value would need to be extracted from the raw parse if needed
	// For now, we leave Seq as 0 (default)

	return nil
}

// parseEnvironmentBru parses environment .bru file content
func parseEnvironmentBru(data string, metadata *ItemMetadata) error {
	// Environment files use a different format - parse using EnvToJSON
	// EnvDocument only contains Variables, not a name field
	// The environment name is typically derived from the filename
	_, err := bruno.EnvToJSON(data)
	if err != nil {
		return fmt.Errorf("failed to parse environment bru file: %w", err)
	}

	// Use filename without extension as the environment name
	base := filepath.Base(metadata.Path)
	metadata.Name = strings.TrimSuffix(base, filepath.Ext(base))

	return nil
}

// extractBruMetadata extracts method, URL, and type from parsed bru document
func extractBruMetadata(bruDoc *bruno.BruDocument, metadata *ItemMetadata) error {
	// Check for HTTP request
	if bruDoc.HTTP != nil {
		metadata.Type = "http"
		metadata.Method = strings.ToUpper(bruDoc.HTTP.Method)
		metadata.URL = bruDoc.HTTP.URL
		return nil
	}

	// Check for gRPC request
	if bruDoc.GRPC != nil {
		metadata.Type = "grpc"
		metadata.Method = ""
		metadata.URL = bruDoc.GRPC.URL
		return nil
	}

	// Check for WebSocket request
	if bruDoc.WS != nil {
		metadata.Type = "websocket"
		metadata.Method = ""
		metadata.URL = bruDoc.WS.URL
		return nil
	}

	return fmt.Errorf("no valid request type found in .bru file (expected http, grpc, or ws)")
}

// extractPathParamsFromURL extracts path parameters from URL patterns
// Supports both :param and {{param}} patterns (Bruno uses {{}} for variables)
func extractPathParamsFromURL(url string, pathParams *[]string) {
	// Pattern for :param
	colonPattern := regexp.MustCompile(`:(\w+)`)
	matches := colonPattern.FindAllStringSubmatch(url, -1)
	for _, match := range matches {
		if len(match) > 1 {
			*pathParams = append(*pathParams, match[1])
		}
	}

	// Pattern for {{param}} (Bruno template syntax)
	bracePattern := regexp.MustCompile(`\{\{(\w+)\}\}`)
	matches = bracePattern.FindAllStringSubmatch(url, -1)
	for _, match := range matches {
		if len(match) > 1 {
			*pathParams = append(*pathParams, match[1])
		}
	}

	// Pattern for {param}
	singleBracePattern := regexp.MustCompile(`\{(\w+)\}`)
	matches = singleBracePattern.FindAllStringSubmatch(url, -1)
	for _, match := range matches {
		if len(match) > 1 {
			*pathParams = append(*pathParams, match[1])
		}
	}
}

// removeDuplicates removes duplicate strings from a slice
func removeDuplicates(slice []string) []string {
	keys := make(map[string]bool)
	result := []string{}
	for _, item := range slice {
		if !keys[item] {
			keys[item] = true
			result = append(result, item)
		}
	}
	return result
}
