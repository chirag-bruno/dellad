package bruno

import (
	"strings"
)

// DotenvToJSON parses a .env file content and returns a map of key-value pairs
func DotenvToJSON(input string) map[string]string {
	result := make(map[string]string)
	
	lines := strings.Split(input, "\n")
	
	for _, line := range lines {
		// Skip empty lines and comments
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		
		// Find the first = sign
		eqIdx := strings.Index(line, "=")
		if eqIdx == -1 {
			continue
		}
		
		key := strings.TrimSpace(line[:eqIdx])
		value := line[eqIdx+1:]
		
		// Remove surrounding quotes if present
		value = unquoteValue(value)
		
		// Handle escape sequences
		value = processEscapeSequences(value)
		
		result[key] = value
	}
	
	return result
}

func unquoteValue(value string) string {
	value = strings.TrimSpace(value)
	
	if len(value) < 2 {
		return value
	}
	
	// Check for double quotes
	if strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"") {
		return value[1 : len(value)-1]
	}
	
	// Check for single quotes
	if strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'") {
		return value[1 : len(value)-1]
	}
	
	// Check for backticks
	if strings.HasPrefix(value, "`") && strings.HasSuffix(value, "`") {
		return value[1 : len(value)-1]
	}
	
	return value
}

func processEscapeSequences(value string) string {
	// Process common escape sequences
	replacer := strings.NewReplacer(
		"\\n", "\n",
		"\\r", "\r",
		"\\t", "\t",
		"\\\"", "\"",
		"\\'", "'",
		"\\\\", "\\",
	)
	return replacer.Replace(value)
}

// JsonToDotenv converts a map of key-value pairs back to .env format
func JsonToDotenv(data map[string]string) string {
	var sb strings.Builder
	
	for key, value := range data {
		// Check if value needs quoting
		needsQuotes := strings.ContainsAny(value, " \t\n\r\"'=")
		
		if needsQuotes {
			// Escape double quotes and use double-quoted string
			escapedValue := strings.ReplaceAll(value, "\\", "\\\\")
			escapedValue = strings.ReplaceAll(escapedValue, "\"", "\\\"")
			escapedValue = strings.ReplaceAll(escapedValue, "\n", "\\n")
			escapedValue = strings.ReplaceAll(escapedValue, "\r", "\\r")
			escapedValue = strings.ReplaceAll(escapedValue, "\t", "\\t")
			sb.WriteString(key + "=\"" + escapedValue + "\"\n")
		} else {
			sb.WriteString(key + "=" + value + "\n")
		}
	}
	
	return strings.TrimRight(sb.String(), "\n")
}
