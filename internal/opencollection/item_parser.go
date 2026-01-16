package opencollection

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/spf13/afero"
	"gopkg.in/yaml.v3"
)

// IsRequestFile determines if a file path is a request file
// Excludes:
// - Files in environments/ directory
// - Files named folder.yml or folder.yaml
// - opencollection.yml/yaml files
// - Only includes .yml/.yaml files
func IsRequestFile(filePath string) bool {
	// Must be .yml or .yaml
	ext := filepath.Ext(filePath)
	if ext != ".yml" && ext != ".yaml" {
		return false
	}

	// Exclude opencollection files
	base := filepath.Base(filePath)
	if base == "opencollection.yml" || base == "opencollection.yaml" {
		return false
	}

	// Exclude folder.yml/yaml
	if base == "folder.yml" || base == "folder.yaml" {
		return false
	}

	// Exclude files in environments/ directory
	normalized := filepath.ToSlash(filePath)
	if strings.Contains(normalized, "/environments/") {
		return false
	}

	return true
}

// RequestItem represents a request item in a YAML file
type RequestItem struct {
	HTTP      *HTTPRequest      `yaml:"http,omitempty"`
	GraphQL   *GraphQLRequest   `yaml:"graphql,omitempty"`
	GRPC      *GRPCRequest      `yaml:"grpc,omitempty"`
	WebSocket *WebSocketRequest `yaml:"websocket,omitempty"`
	Params    []Param           `yaml:"params,omitempty"`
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

// ItemMetadata represents parsed metadata from a request file
type ItemMetadata struct {
	Path       string
	Type       string // "http", "graphql", "grpc", "websocket"
	Method     string // HTTP method (for http/graphql)
	URL        string
	PathParams []string
	MTime      time.Time
}

// ParseItemMetadata parses a YAML file and extracts request metadata
func ParseItemMetadata(fs afero.Fs, filePath string) (*ItemMetadata, error) {
	// Read file
	data, err := afero.ReadFile(fs, filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Parse YAML
	var item RequestItem
	if err := yaml.Unmarshal(data, &item); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	// Get file modification time
	fileInfo, err := fs.Stat(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat file: %w", err)
	}
	mtime := fileInfo.ModTime()

	// Determine type and extract metadata
	metadata := &ItemMetadata{
		Path:       filePath,
		PathParams: []string{},
		MTime:      mtime,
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
		return nil, fmt.Errorf("no valid request type found (http, graphql, grpc, or websocket)")
	}

	// Remove duplicates from path params
	metadata.PathParams = removeDuplicates(metadata.PathParams)

	return metadata, nil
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
