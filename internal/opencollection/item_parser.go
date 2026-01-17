package opencollection

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/chirag-bruno/dellad/internal/collections"
	"github.com/spf13/afero"
	"gopkg.in/yaml.v3"
)

// GetFileCategory determines the category of a .yml/.yaml file
// Returns the category and whether the file is a valid yaml file
func GetFileCategory(filePath string) (collections.FileCategory, bool) {
	// Must be .yml or .yaml
	ext := filepath.Ext(filePath)
	if ext != ".yml" && ext != ".yaml" {
		return "", false
	}

	base := filepath.Base(filePath)

	// Check for opencollection.yml/yaml
	if base == "opencollection.yml" || base == "opencollection.yaml" {
		return collections.FileCategoryCollection, true
	}

	// Check for folder.yml/yaml
	if base == "folder.yml" || base == "folder.yaml" {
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

// IsRequestFile determines if a file path is a request file
// Excludes:
// - Files in environments/ directory
// - Files named folder.yml or folder.yaml
// - opencollection.yml/yaml files
// - Only includes .yml/.yaml files
func IsRequestFile(filePath string) bool {
	category, valid := GetFileCategory(filePath)
	return valid && category == collections.FileCategoryRequest
}

// IsParsableFile determines if a file should be parsed (any .yml/.yaml file)
func IsParsableFile(filePath string) bool {
	_, valid := GetFileCategory(filePath)
	return valid
}

// RequestItem represents a request item in a YAML file
type RequestItem struct {
	Info      *ItemInfo         `yaml:"info,omitempty"`
	HTTP      *HTTPRequest      `yaml:"http,omitempty"`
	GraphQL   *GraphQLRequest   `yaml:"graphql,omitempty"`
	GRPC      *GRPCRequest      `yaml:"grpc,omitempty"`
	WebSocket *WebSocketRequest `yaml:"websocket,omitempty"`
	Params    []Param           `yaml:"params,omitempty"`
}

// ItemInfo represents the info block in a YAML file
type ItemInfo struct {
	Name string `yaml:"name"`
	Type string `yaml:"type"`
	Seq  int    `yaml:"seq"`
}

// HTTPRequest represents an HTTP request
type HTTPRequest struct {
	Method string `yaml:"method"`
	URL    string `yaml:"url"`
}

// GraphQLRequest represents a GraphQL request
type GraphQLRequest struct {
	Method string `yaml:"method"`
	URL    string `yaml:"url"`
}

// GRPCRequest represents a gRPC request
type GRPCRequest struct {
	URL string `yaml:"url"`
}

// WebSocketRequest represents a WebSocket request
type WebSocketRequest struct {
	URL string `yaml:"url"`
}

// Param represents a parameter
type Param struct {
	Name string `yaml:"name"`
	Type string `yaml:"type"`
}

// FolderYAML represents a folder.yml/yaml file
type FolderYAML struct {
	Info *FolderInfo `yaml:"info,omitempty"`
}

// FolderInfo represents the info block in a folder.yml file
type FolderInfo struct {
	Name string `yaml:"name"`
	Seq  int    `yaml:"seq"`
}

// EnvironmentYAML represents an environment .yml/.yaml file
type EnvironmentYAML struct {
	Name      string           `yaml:"name"`
	Variables []EnvironmentVar `yaml:"variables,omitempty"`
}

// EnvironmentVar represents a variable in an environment file
type EnvironmentVar struct {
	Name     string `yaml:"name"`
	Value    string `yaml:"value"`
	Disabled bool   `yaml:"disabled,omitempty"`
	Secret   bool   `yaml:"secret,omitempty"`
}

// ItemMetadata represents parsed metadata from a YAML file
type ItemMetadata struct {
	Path         string
	FileCategory collections.FileCategory
	Type         string // "http", "graphql", "grpc", "websocket" (for requests)
	Method       string // HTTP method (for http/graphql requests)
	URL          string // URL (for requests)
	PathParams   []string
	Name         string // Name from info block (for folders/environments)
	Seq          int    // Sequence number (for folders)
	MTime        time.Time
}

// ParseItemMetadata parses a YAML file and extracts metadata based on file category
func ParseItemMetadata(fs afero.Fs, filePath string) (*ItemMetadata, error) {
	// Determine file category
	category, valid := GetFileCategory(filePath)
	if !valid {
		return nil, fmt.Errorf("not a valid .yml/.yaml file: %s", filePath)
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
		// opencollection.yml/yaml - parse as collection metadata
		if err := parseCollectionYAML(data, metadata); err != nil {
			return nil, fmt.Errorf("failed to parse opencollection file: %w", err)
		}

	case collections.FileCategoryFolder:
		// folder.yml/yaml - parse as folder metadata
		if err := parseFolderYAML(data, metadata); err != nil {
			return nil, fmt.Errorf("failed to parse folder file: %w", err)
		}

	case collections.FileCategoryEnvironment:
		// Environment .yml/.yaml file
		if err := parseEnvironmentYAML(data, metadata); err != nil {
			return nil, fmt.Errorf("failed to parse environment file: %w", err)
		}

	case collections.FileCategoryRequest:
		// Request .yml/.yaml file
		if err := parseRequestYAML(data, metadata); err != nil {
			return nil, err
		}
	}

	return metadata, nil
}

// parseCollectionYAML parses opencollection.yml/yaml file content
func parseCollectionYAML(data []byte, metadata *ItemMetadata) error {
	// Use the existing Collection type from types.go
	var collection Collection
	if err := yaml.Unmarshal(data, &collection); err != nil {
		return fmt.Errorf("failed to parse YAML: %w", err)
	}

	// Extract name from info
	metadata.Name = collection.Info.Name

	return nil
}

// parseFolderYAML parses folder.yml/yaml file content
func parseFolderYAML(data []byte, metadata *ItemMetadata) error {
	var folder FolderYAML
	if err := yaml.Unmarshal(data, &folder); err != nil {
		return fmt.Errorf("failed to parse YAML: %w", err)
	}

	// Extract name and seq from info
	if folder.Info != nil {
		metadata.Name = folder.Info.Name
		metadata.Seq = folder.Info.Seq
	}

	return nil
}

// parseEnvironmentYAML parses environment .yml/.yaml file content
func parseEnvironmentYAML(data []byte, metadata *ItemMetadata) error {
	var env EnvironmentYAML
	if err := yaml.Unmarshal(data, &env); err != nil {
		return fmt.Errorf("failed to parse YAML: %w", err)
	}

	// Extract environment name
	if env.Name != "" {
		metadata.Name = env.Name
	} else {
		// Fallback: use filename without extension as name
		base := filepath.Base(metadata.Path)
		metadata.Name = strings.TrimSuffix(base, filepath.Ext(base))
	}

	return nil
}

// parseRequestYAML parses request .yml/.yaml file content
func parseRequestYAML(data []byte, metadata *ItemMetadata) error {
	var item RequestItem
	if err := yaml.Unmarshal(data, &item); err != nil {
		return fmt.Errorf("failed to parse YAML: %w", err)
	}

	// Extract name from info if present
	if item.Info != nil {
		metadata.Name = item.Info.Name
	}

	// Extract path params from params field with type="path"
	for _, param := range item.Params {
		if param.Type == "path" {
			metadata.PathParams = append(metadata.PathParams, param.Name)
		}
	}

	// Determine request type and extract URL/method
	if item.HTTP != nil {
		metadata.Type = "http"
		metadata.Method = item.HTTP.Method
		metadata.URL = item.HTTP.URL
		extractPathParamsFromURL(metadata.URL, &metadata.PathParams)
	} else if item.GraphQL != nil {
		metadata.Type = "graphql"
		metadata.Method = item.GraphQL.Method
		metadata.URL = item.GraphQL.URL
		extractPathParamsFromURL(metadata.URL, &metadata.PathParams)
	} else if item.GRPC != nil {
		metadata.Type = "grpc"
		metadata.URL = item.GRPC.URL
		extractPathParamsFromURL(metadata.URL, &metadata.PathParams)
	} else if item.WebSocket != nil {
		metadata.Type = "websocket"
		metadata.URL = item.WebSocket.URL
		extractPathParamsFromURL(metadata.URL, &metadata.PathParams)
	} else {
		return fmt.Errorf("no valid request type found (http, graphql, grpc, or websocket)")
	}

	// Remove duplicates from path params
	metadata.PathParams = removeDuplicates(metadata.PathParams)

	return nil
}

// extractPathParamsFromURL extracts path parameters from URL patterns
// Supports both :param and {param} patterns
func extractPathParamsFromURL(url string, pathParams *[]string) {
	// Pattern for :param
	colonPattern := regexp.MustCompile(`:(\w+)`)
	matches := colonPattern.FindAllStringSubmatch(url, -1)
	for _, match := range matches {
		if len(match) > 1 {
			*pathParams = append(*pathParams, match[1])
		}
	}

	// Pattern for {param}
	bracePattern := regexp.MustCompile(`\{(\w+)\}`)
	matches = bracePattern.FindAllStringSubmatch(url, -1)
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
