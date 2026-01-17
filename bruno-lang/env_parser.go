package bruno

import (
	"regexp"
	"strings"
)

// EnvToJSON parses an environment .bru file content and returns an EnvDocument
func EnvToJSON(input string) (*EnvDocument, error) {
	doc := &EnvDocument{
		Variables: []EnvVariable{},
	}
	
	// Parse vars block (regular variables)
	parseEnvVars(input, doc)
	
	// Parse vars:secret array block
	parseEnvSecretVars(input, doc)
	
	return doc, nil
}

func parseEnvVars(input string, doc *EnvDocument) {
	// Match vars { ... } block (but not vars:secret)
	re := regexp.MustCompile(`(?s)(?:^|\n)vars\s*\{([^}]*)\}`)
	matches := re.FindStringSubmatch(input)
	if len(matches) < 2 {
		return
	}
	
	content := matches[1]
	lines := strings.Split(content, "\n")
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		
		// Check for multiline value (''')
		if strings.Contains(line, ":") {
			colonIdx := strings.Index(line, ":")
			key := strings.TrimSpace(line[:colonIdx])
			value := strings.TrimSpace(line[colonIdx+1:])
			
			enabled := true
			if strings.HasPrefix(key, "~") {
				key = key[1:]
				enabled = false
			}
			
			// Handle multiline values
			if strings.HasPrefix(value, "'''") {
				// Need to extract multiline content
				multilineValue := extractMultilineValue(content, line)
				value = multilineValue
			}
			
			doc.Variables = append(doc.Variables, EnvVariable{
				Name:    key,
				Value:   value,
				Enabled: enabled,
				Secret:  false,
			})
		}
	}
}

func parseEnvSecretVars(input string, doc *EnvDocument) {
	// Match vars:secret [ ... ] block
	re := regexp.MustCompile(`(?s)vars:secret\s*\[([^\]]*)\]`)
	matches := re.FindStringSubmatch(input)
	if len(matches) < 2 {
		return
	}
	
	content := matches[1]
	
	// Parse comma-separated or newline-separated values
	// Remove whitespace and split
	content = strings.TrimSpace(content)
	
	var items []string
	if strings.Contains(content, ",") {
		items = strings.Split(content, ",")
	} else {
		items = strings.Split(content, "\n")
	}
	
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		
		enabled := true
		if strings.HasPrefix(item, "~") {
			item = item[1:]
			enabled = false
		}
		
		doc.Variables = append(doc.Variables, EnvVariable{
			Name:    item,
			Value:   "",
			Enabled: enabled,
			Secret:  true,
		})
	}
}

func extractMultilineValue(fullContent, startLine string) string {
	// Find the start position
	startIdx := strings.Index(fullContent, startLine)
	if startIdx == -1 {
		return ""
	}
	
	// Find ''' after the colon in the line
	afterStart := fullContent[startIdx:]
	colonIdx := strings.Index(afterStart, ":")
	if colonIdx == -1 {
		return ""
	}
	
	afterColon := afterStart[colonIdx+1:]
	tripleQuoteStart := strings.Index(afterColon, "'''")
	if tripleQuoteStart == -1 {
		return ""
	}
	
	// Find closing '''
	contentStart := tripleQuoteStart + 3
	afterOpenQuote := afterColon[contentStart:]
	tripleQuoteEnd := strings.Index(afterOpenQuote, "'''")
	if tripleQuoteEnd == -1 {
		return ""
	}
	
	multilineContent := afterOpenQuote[:tripleQuoteEnd]
	
	// Process multiline content - remove 4-space indentation
	lines := strings.Split(multilineContent, "\n")
	var result []string
	for _, line := range lines {
		if len(line) >= 4 && line[:4] == "    " {
			result = append(result, line[4:])
		} else {
			result = append(result, strings.TrimLeft(line, " \t"))
		}
	}
	
	return strings.TrimSpace(strings.Join(result, "\n"))
}

// JsonToEnv converts an EnvDocument back to .bru format
func JsonToEnv(doc *EnvDocument) string {
	var sb strings.Builder
	
	// Separate regular and secret vars
	var regularVars []EnvVariable
	var secretVars []EnvVariable
	
	for _, v := range doc.Variables {
		if v.Secret {
			secretVars = append(secretVars, v)
		} else {
			regularVars = append(regularVars, v)
		}
	}
	
	// Write regular vars
	if len(regularVars) > 0 {
		sb.WriteString("vars {\n")
		for _, v := range regularVars {
			prefix := ""
			if !v.Enabled {
				prefix = "~"
			}
			
			// Check if multiline
			if strings.Contains(v.Value, "\n") {
				sb.WriteString("  " + prefix + v.Name + ": '''\n")
				// Indent each line by 4 spaces
				lines := strings.Split(v.Value, "\n")
				for _, line := range lines {
					sb.WriteString("    " + line + "\n")
				}
				sb.WriteString("  '''\n")
			} else {
				sb.WriteString("  " + prefix + v.Name + ": " + v.Value + "\n")
			}
		}
		sb.WriteString("}\n")
	}
	
	// Write secret vars
	if len(secretVars) > 0 {
		if len(regularVars) > 0 {
			sb.WriteString("\n")
		}
		sb.WriteString("vars:secret [\n")
		for _, v := range secretVars {
			prefix := ""
			if !v.Enabled {
				prefix = "~"
			}
			sb.WriteString("  " + prefix + v.Name + "\n")
		}
		sb.WriteString("]")
	}
	
	return strings.TrimRight(sb.String(), "\n")
}
