package bruno

import (
	"regexp"
	"strings"
)

// Pair represents a key-value pair during parsing
type Pair struct {
	Key   string
	Value interface{}
}

// mergeBlock merges a parsed block into the document
func mergeBlock(doc *BruDocument, block interface{}) {
	switch v := block.(type) {
	case *Meta:
		doc.Meta = v
	case *HTTPRequest:
		doc.HTTP = v
	case *GRPCRequest:
		doc.GRPC = v
	case *WSRequest:
		doc.WS = v
	case []KeyValuePair:
		if doc.Params == nil {
			doc.Params = []KeyValuePair{}
		}
		doc.Params = append(doc.Params, v...)
	case map[string]interface{}:
		// Handle http block (can come from body default)
		if http, ok := v["http"].(*HTTPRequest); ok {
			if doc.HTTP == nil {
				doc.HTTP = http
			} else {
				// Merge: update existing HTTP with new values
				if http.Body != "" {
					doc.HTTP.Body = http.Body
				}
				if http.URL != "" {
					doc.HTTP.URL = http.URL
				}
				if http.Auth != "" {
					doc.HTTP.Auth = http.Auth
				}
			}
		}
		if headers, ok := v["headers"].([]KeyValuePair); ok {
			doc.Headers = headers
		}
		if metadata, ok := v["metadata"].([]KeyValuePair); ok {
			doc.Metadata = metadata
		}
		if auth, ok := v["auth"].(*Auth); ok {
			doc.Auth = auth
		}
		if body, ok := v["body"].(*Body); ok {
			doc.Body = body
		}
		if vars, ok := v["vars"].(*Vars); ok {
			doc.Vars = vars
		}
		if assertions, ok := v["assertions"].([]KeyValuePair); ok {
			doc.Assertions = assertions
		}
		if script, ok := v["script"].(*Script); ok {
			doc.Script = script
		}
		if tests, ok := v["tests"].(string); ok {
			doc.Tests = tests
		}
		if settings, ok := v["settings"].(*Settings); ok {
			doc.Settings = settings
		}
		if docs, ok := v["docs"].(string); ok {
			doc.Docs = docs
		}
		if examples, ok := v["examples"].([]interface{}); ok {
			for _, e := range examples {
				if ex, ok := e.(*Example); ok {
					doc.Examples = append(doc.Examples, ex)
				} else if str, ok := e.(string); ok {
					// Raw example content - parse it
					ex := parseExampleContent(str)
					doc.Examples = append(doc.Examples, ex)
				}
			}
		}
		// OAuth2 additional params
		if kvps, ok := v["oauth2_additional_params_auth_req_headers"].([]KeyValuePair); ok {
			doc.OAuth2AdditionalParamsAuthReqHeaders = kvps
		}
		if kvps, ok := v["oauth2_additional_params_auth_req_queryparams"].([]KeyValuePair); ok {
			doc.OAuth2AdditionalParamsAuthReqQueryParams = kvps
		}
		if kvps, ok := v["oauth2_additional_params_access_token_req_headers"].([]KeyValuePair); ok {
			doc.OAuth2AdditionalParamsAccessTokenReqHeaders = kvps
		}
		if kvps, ok := v["oauth2_additional_params_access_token_req_queryparams"].([]KeyValuePair); ok {
			doc.OAuth2AdditionalParamsAccessTokenReqQueryParams = kvps
		}
		if kvps, ok := v["oauth2_additional_params_access_token_req_body"].([]KeyValuePair); ok {
			doc.OAuth2AdditionalParamsAccessTokenReqBody = kvps
		}
		if kvps, ok := v["oauth2_additional_params_refresh_token_req_headers"].([]KeyValuePair); ok {
			doc.OAuth2AdditionalParamsRefreshTokenReqHeaders = kvps
		}
		if kvps, ok := v["oauth2_additional_params_refresh_token_req_queryparams"].([]KeyValuePair); ok {
			doc.OAuth2AdditionalParamsRefreshTokenReqQueryParams = kvps
		}
		if kvps, ok := v["oauth2_additional_params_refresh_token_req_body"].([]KeyValuePair); ok {
			doc.OAuth2AdditionalParamsRefreshTokenReqBody = kvps
		}
	}
}

// parseExampleContent parses raw example content string into an Example struct
func parseExampleContent(content string) *Example {
	example := &Example{}
	lines := strings.Split(content, "\n")

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])

		if strings.HasPrefix(line, "name:") {
			example.Name = strings.TrimSpace(strings.TrimPrefix(line, "name:"))
		} else if strings.HasPrefix(line, "description:") {
			example.Description = strings.TrimSpace(strings.TrimPrefix(line, "description:"))
		}
		// Request and response parsing would need more complex nested block parsing
		// For now, capture them as-is. Full implementation would require sub-parsing.
	}

	return example
}

// buildHTTPRequest builds an HTTPRequest from pairs
func buildHTTPRequest(method string, pairs []Pair) *HTTPRequest {
	http := &HTTPRequest{Method: method}
	for _, p := range pairs {
		switch p.Key {
		case "url":
			http.URL = p.Value.(string)
		case "body":
			http.Body = p.Value.(string)
		case "auth":
			http.Auth = p.Value.(string)
		}
	}
	return http
}

// buildKeyValuePairs builds KeyValuePair slice from pairs
func buildKeyValuePairs(pairs []Pair, paramType string) []KeyValuePair {
	result := []KeyValuePair{}
	for _, p := range pairs {
		enabled := true
		key := p.Key
		if strings.HasPrefix(key, "~") {
			key = key[1:]
			enabled = false
		}
		value := ""
		if str, ok := p.Value.(string); ok {
			value = str
		}
		kvp := KeyValuePair{
			Name:    key,
			Value:   value,
			Enabled: enabled,
		}
		if paramType != "" {
			kvp.Type = paramType
		}
		result = append(result, kvp)
	}
	return result
}

// buildMultipartFormItem builds a MultipartFormItem from a pair
func buildMultipartFormItem(p Pair) MultipartFormItem {
	enabled := true
	key := p.Key
	if strings.HasPrefix(key, "~") {
		key = key[1:]
		enabled = false
	}

	value := ""
	if str, ok := p.Value.(string); ok {
		value = str
	}

	item := MultipartFormItem{
		Name:    key,
		Value:   value,
		Enabled: enabled,
		Type:    "text",
	}

	// Extract contentType annotation
	if strings.Contains(value, "@contentType(") {
		// Match pattern: value @contentType(contentType)
		re := regexp.MustCompile(`^(.*?)\s*@contentType\((.*?)\)\s*$`)
		matches := re.FindStringSubmatch(value)
		if len(matches) > 2 {
			item.Value = strings.TrimSpace(matches[1])
			item.ContentType = strings.TrimSpace(matches[2])
		} else {
			item.ContentType = ""
		}
	} else {
		item.ContentType = ""
	}

	// Check for @file() syntax
	if strings.HasPrefix(value, "@file(") && strings.HasSuffix(value, ")") {
		fileStr := strings.TrimPrefix(value, "@file(")
		fileStr = strings.TrimSuffix(fileStr, ")")
		item.Type = "file"
		item.ValueArray = strings.Split(fileStr, "|")
	}

	return item
}

// buildFileItem builds a FileItem from a pair
func buildFileItem(p Pair) FileItem {
	selected := true
	key := p.Key
	if strings.HasPrefix(key, "~") {
		selected = false
	}

	value := ""
	if str, ok := p.Value.(string); ok {
		value = str
	}

	item := FileItem{
		Selected: selected,
	}

	// Extract contentType annotation first
	if strings.Contains(value, "@contentType(") {
		// Match pattern: value @contentType(contentType)
		re := regexp.MustCompile(`^(.*?)\s*@contentType\((.*?)\)\s*$`)
		matches := re.FindStringSubmatch(value)
		if len(matches) > 2 {
			value = strings.TrimSpace(matches[1])
			item.ContentType = strings.TrimSpace(matches[2])
		} else {
			item.ContentType = ""
		}
	} else {
		item.ContentType = ""
	}

	// Check for @file() syntax
	if strings.HasPrefix(value, "@file(") && strings.HasSuffix(value, ")") {
		fileStr := strings.TrimPrefix(value, "@file(")
		fileStr = strings.TrimSuffix(fileStr, ")")
		item.FilePath = fileStr
		// When @file() is found, name, value, and enabled are removed
		// Only filePath, contentType, and selected remain
	}

	return item
}
