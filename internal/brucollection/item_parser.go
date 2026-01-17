package brucollection

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	bruno "github.com/chirag-bruno/bruno-lang"
	"github.com/spf13/afero"
)

// IsRequestFile determines if a file path is a Bruno request file (.bru)
// Excludes:
// - Files in environments/ directory
// - collection.bru files
// - Only includes .bru files
func IsRequestFile(filePath string) bool {
	// Must be .bru
	ext := filepath.Ext(filePath)
	if ext != ".bru" {
		return false
	}

	// Exclude collection.bru
	base := filepath.Base(filePath)
	if base == "collection.bru" {
		return false
	}

	// Exclude files in environments/ directory
	normalized := filepath.ToSlash(filePath)
	if strings.Contains(normalized, "/environments/") {
		return false
	}

	return true
}

// ItemMetadata represents parsed metadata from a .bru request file
type ItemMetadata struct {
	Path       string
	Type       string // "http", "graphql", "grpc", "websocket"
	Method     string // HTTP method
	URL        string
	PathParams []string
	MTime      time.Time
}

// ParseItemMetadata parses a .bru file and extracts request metadata
func ParseItemMetadata(fs afero.Fs, filePath string) (*ItemMetadata, error) {
	// Read file
	data, err := afero.ReadFile(fs, filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Parse using bruno-lang
	bruDoc, err := bruno.BruToJSONDoc(string(data))
	if err != nil {
		return nil, fmt.Errorf("failed to parse .bru file: %w", err)
	}

	// Get file modification time
	fileInfo, err := fs.Stat(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat file: %w", err)
	}
	mtime := fileInfo.ModTime()

	// Extract metadata from parsed bru data
	metadata := &ItemMetadata{
		Path:       filePath,
		PathParams: []string{},
		MTime:      mtime,
	}

	// Determine request type and extract URL/method from bru data
	if err := extractBruMetadata(bruDoc, metadata); err != nil {
		return nil, err
	}

	// Extract path params from URL
	extractPathParamsFromURL(metadata.URL, &metadata.PathParams)

	// Remove duplicates from path params
	metadata.PathParams = removeDuplicates(metadata.PathParams)

	return metadata, nil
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
